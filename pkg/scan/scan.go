package scan

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

const (
	maxPixels          = 50_000_000
	maxZipEntries      = 20000
	maxZipExpandedSize = 2 << 30
	maxStreamSize      = 64 << 20
	maxScanBudget      = 512 << 20
	headSize           = 512
)

// Files that run code, launch other programs or carry macros when opened.
var blockedExtensions = toSet(
	".exe", ".dll", ".sys", ".drv", ".ocx", ".msi", ".msp", ".mst", ".bat", ".cmd", ".com", ".scr", ".pif", ".lnk", ".url", ".reg",
	".cpl", ".inf", ".msc", ".scf", ".ps1", ".psm1", ".psd1", ".ps1xml", ".psc1", ".vbs", ".vbe", ".vb", ".vba", ".bas", ".wsf", ".wsc", ".wsh", ".ws",
	".js", ".jse", ".mjs", ".cjs", ".hta", ".sh", ".bash", ".zsh", ".ksh", ".csh", ".command", ".py", ".pyw", ".pyc", ".pl", ".rb", ".php", ".tcl", ".lua",
	".jar", ".class", ".jnlp", ".app", ".apk", ".ipa", ".appx", ".msix", ".appref-ms", ".swf", ".chm", ".gadget", ".xll", ".wll",
	".scpt", ".scptd", ".applescript", ".workflow", ".action", ".terminal", ".webloc", ".desktop", ".pkg", ".mpkg",
	".settingcontent-ms", ".library-ms", ".iqy", ".slk", ".dif", ".mdb", ".accdb", ".rtf", ".one", ".pub",
	".docm", ".dotm", ".xlsm", ".xltm", ".xlam", ".pptm", ".potm", ".ppam", ".sldm", ".xls", ".xlt", ".xla", ".xlw",
	".html", ".htm", ".xhtml", ".shtml", ".mht", ".mhtml", ".svg", ".xsl", ".xslt", ".xaml",
)

// Archives and disk images whose content can't be inspected here.
var unscannableExtensions = toSet(
	".7z", ".rar", ".gz", ".tgz", ".bz2", ".xz", ".zst", ".tar", ".cab", ".dmg", ".iso", ".img", ".vhd", ".vhdx", ".lz", ".lzma", ".z",
)

var officeExtensions = toSet(".docx", ".xlsx", ".pptx", ".odt", ".ods", ".odp")

var expectedTypes = map[string]string{
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".zip":  "application/zip",
	".docx": "application/zip",
	".xlsx": "application/zip",
	".pptx": "application/zip",
	".odt":  "application/zip",
	".ods":  "application/zip",
	".odp":  "application/zip",
}

var (
	oleSignature = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
	// UTF-16 stream names inside old Office files: the VBA project, and the Workbook stream that can hold Excel 4 macros.
	oleVBAMarker      = "_\x00v\x00b\x00a\x00_\x00p\x00r\x00o\x00j\x00e\x00c\x00t\x00"
	oleWorkbookMarker = "w\x00o\x00r\x00k\x00b\x00o\x00o\x00k\x00"
	peMarker          = "this program cannot be run in dos mode"
	scriptMarkers     = []string{"<script", "<?php", "<iframe", "javascript:", "onerror=", "onload="}
	svgMarkers        = []string{"<foreignobject", "onclick="}
	// Everything that is read inside a file, however deep, is searched for these.
	contentMarkers = append(slices.Clone(scriptMarkers), peMarker, "file://")
	// PDF names that start code, open other files or hide programs.
	pdfActiveNames = toSet(
		"javascript", "js", "launch", "embeddedfile", "embeddedfiles", "richmedia", "xfa",
		"submitform", "importdata", "gotor", "gotoe", "movie", "rendition", "3d",
	)
	// Relationship types that pull in macros, remote templates or embedded objects.
	relationshipMarkers = []string{"relationships/attachedtemplate", "relationships/oleobject", "relationships/frame", "relationships/subdocument"}
	// Parts of Office and ODF packages that hold macros or embedded objects.
	packageFolderMarkers = []string{"basic/", "scripts/", "macrosheets/", "embeddings/", "activex/"}
)

var (
	errUnscannableArchive = errors.New("this archive can't be scanned. Upload the files inside, or a ZIP, instead")
	errTooManyEntries     = errors.New("this ZIP has too many files and is blocked")
	errTooLarge           = errors.New("this file expands too much to scan completely")
	errUnsupportedFilter  = errors.New("this PDF uses a data format that can't be scanned")
)

// Extension returns the lowercase extension and ignores trailing dots and spaces, which Windows drops.
func Extension(filename string) string {
	return strings.ToLower(filepath.Ext(strings.TrimRight(filename, ". ")))
}

// Check returns an error with a plain reason when the file could carry dangerous code.
func Check(path, filename string) error {
	extension := Extension(filename)
	if blockedExtensions[extension] {
		return fmt.Errorf("%s files can run code and are blocked", extension)
	}
	if unscannableExtensions[extension] {
		return errUnscannableArchive
	}

	head, err := readHead(path)
	if err != nil {
		return err
	}
	if reason := programReason(head); reason != "" {
		return errors.New(reason + " and is blocked")
	}
	if isArchive(head) {
		return errUnscannableArchive
	}

	sniffedType, _, _ := strings.Cut(http.DetectContentType(head), ";")
	if expectedType, isKnown := expectedTypes[extension]; isKnown && sniffedType != expectedType {
		return fmt.Errorf("this file is not a real %s file and is blocked", extension)
	}

	switch {
	case sniffedType == "application/zip":
		return checkZip(path, officeExtensions[extension])
	case sniffedType == "application/pdf":
		err = checkPDF(path)
	case sniffedType == "image/png" || sniffedType == "image/jpeg":
		err = checkImage(path, sniffedType)
	case bytes.HasPrefix(head, oleSignature):
		if err = checkMarkers(path, "this Office file contains macros and is blocked", false, oleVBAMarker); err == nil {
			err = checkMarkers(path, "old Excel files can hide Excel 4 macros. Save it as .xlsx and upload that", false, oleWorkbookMarker)
		}
		if err == nil {
			err = checkMarkers(path, "this Office file contains a script and is blocked", false, contentMarkers...)
		}
	case sniffedType == "text/html":
		err = errors.New("web pages can run scripts and are blocked")
	case strings.HasPrefix(sniffedType, "text/"):
		err = checkMarkers(path, "this file contains a script and is blocked", true, contentMarkers...)
	default:
		err = checkMarkers(path, "this file contains a script or program and is blocked", false, contentMarkers...)
	}
	if err != nil {
		return err
	}
	// A ZIP can hide behind another file type, for example after an image or junk bytes.
	return checkHiddenZip(path)
}

func checkPDF(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	// pdfcpu reads the file like a viewer does, including compressed object streams and escaped names.
	context, err := api.ReadContext(file, model.NewDefaultConfiguration())
	if err != nil {
		return errors.New("this PDF is damaged, encrypted or can't be scanned")
	}
	budget := int64(maxScanBudget)
	for _, entry := range context.Table {
		if entry == nil || entry.Free || entry.Object == nil {
			continue
		}
		if reason := findActiveContent(entry.Object); reason != "" {
			return errors.New(reason)
		}
		if stream, isStream := entry.Object.(types.StreamDict); isStream {
			if err := checkPDFStream(stream, &budget); err != nil {
				return err
			}
		}
	}
	return nil
}

var nameEscape = regexp.MustCompile(`#[0-9A-Fa-f]{2}`)

// isActiveName decodes names like /J#61vaScript the way PDF viewers do, then compares them.
func isActiveName(name string) (string, bool) {
	decoded := nameEscape.ReplaceAllStringFunc(name, func(escape string) string {
		value, _ := strconv.ParseUint(escape[1:], 16, 8)
		return string([]byte{byte(value)})
	})
	lowered := strings.ToLower(decoded)
	return lowered, pdfActiveNames[lowered]
}

func activeNameReason(name string) string {
	if strings.HasPrefix(name, "embeddedfile") {
		return "this PDF has attached files, which can hide programs, and is blocked"
	}
	return fmt.Sprintf("this PDF contains /%s (JavaScript or an action that starts a program or opens files) and is blocked", name)
}

// findActiveContent walks every object and returns a reason when it holds an active name or a script in its text.
func findActiveContent(object types.Object) string {
	switch value := object.(type) {
	case types.Name:
		if decoded, isActive := isActiveName(string(value)); isActive {
			return activeNameReason(decoded)
		}
	case types.StringLiteral:
		return textReason(string(value))
	case types.HexLiteral:
		if decoded, err := hex.DecodeString(string(value)); err == nil {
			return textReason(string(decoded))
		}
	case types.Dict:
		for key, item := range value {
			if decoded, isActive := isActiveName(key); isActive {
				return activeNameReason(decoded)
			}
			if reason := findActiveContent(item); reason != "" {
				return reason
			}
		}
	case types.StreamDict:
		return findActiveContent(value.Dict)
	case types.Array:
		for _, item := range value {
			if reason := findActiveContent(item); reason != "" {
				return reason
			}
		}
	}
	return ""
}

func textReason(text string) string {
	lowered := strings.ReplaceAll(strings.ToLower(text), "\x00", "")
	for _, marker := range contentMarkers {
		if strings.Contains(lowered, marker) {
			return "this PDF contains a script or file link in its text and is blocked"
		}
	}
	return ""
}

func checkPDFStream(stream types.StreamDict, budget *int64) error {
	data, err := decodeStream(stream, budget)
	if err != nil {
		return err
	}
	head := data[:min(len(data), headSize)]
	if programReason(head) != "" || isArchive(head) || bytes.HasPrefix(head, []byte("PK\x03\x04")) || bytes.HasPrefix(head, []byte("%PDF-")) {
		return errors.New("this PDF hides a program, archive or document inside its data and is blocked")
	}
	found, err := scanReader(bytes.NewReader(data), false, contentMarkers...)
	if err != nil {
		return err
	}
	if found != "" {
		return errors.New("this PDF contains a script inside its data and is blocked")
	}
	return nil
}

// decodeStream undoes the stream filters with size limits, so a compressed bomb can't exhaust memory.
func decodeStream(stream types.StreamDict, budget *int64) ([]byte, error) {
	data := stream.Raw
	for _, streamFilter := range stream.FilterPipeline {
		var err error
		switch streamFilter.Name {
		case "FlateDecode", "Fl":
			data, err = inflate(data, budget)
		case "ASCIIHexDecode", "AHx":
			data, err = decodeHex(data)
		case "ASCII85Decode", "A85":
			data, err = decodeASCII85(data, budget)
		case "RunLengthDecode", "RL":
			data, err = decodeRunLength(data, budget)
		case "DCTDecode", "DCT", "JPXDecode", "CCITTFaxDecode", "CCF", "JBIG2Decode":
			return data, nil
		default:
			return nil, errUnsupportedFilter
		}
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func streamLimit(budget *int64) int64 {
	return min(*budget, maxStreamSize)
}

// readLimited reads a decoder to the end, fails when it is too large, and charges the budget.
func readLimited(reader io.Reader, budget *int64) ([]byte, error) {
	limit := streamLimit(budget)
	decoded, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if int64(len(decoded)) > limit {
		return nil, errTooLarge
	}
	*budget -= int64(len(decoded))
	if err != nil && len(decoded) == 0 {
		return nil, errUnsupportedFilter
	}
	// Viewers accept a damaged end of stream, so whatever was decoded is scanned.
	return decoded, nil
}

func inflate(data []byte, budget *int64) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, errUnsupportedFilter
	}
	defer reader.Close()
	return readLimited(reader, budget)
}

func decodeHex(data []byte) ([]byte, error) {
	text, _, _ := bytes.Cut(data, []byte(">"))
	text = bytes.Join(bytes.Fields(text), nil)
	if len(text)%2 == 1 {
		text = append(text, '0')
	}
	decoded, err := hex.DecodeString(string(text))
	if err != nil {
		return nil, errUnsupportedFilter
	}
	return decoded, nil
}

func decodeASCII85(data []byte, budget *int64) ([]byte, error) {
	text := bytes.TrimPrefix(bytes.TrimSpace(data), []byte("<~"))
	text, _, _ = bytes.Cut(text, []byte("~>"))
	return readLimited(ascii85.NewDecoder(bytes.NewReader(bytes.Join(bytes.Fields(text), nil))), budget)
}

func decodeRunLength(data []byte, budget *int64) ([]byte, error) {
	limit := streamLimit(budget)
	var decoded []byte
	for position := 0; position < len(data); {
		length := int(data[position])
		position++
		switch {
		case length == 128:
			position = len(data)
		case length < 128:
			end := min(position+length+1, len(data))
			decoded = append(decoded, data[position:end]...)
			position = end
		case position < len(data):
			decoded = append(decoded, bytes.Repeat(data[position:position+1], 257-length)...)
			position++
		}
		if int64(len(decoded)) > limit {
			return nil, errTooLarge
		}
	}
	*budget -= int64(len(decoded))
	return decoded, nil
}

func checkImage(path, sniffedType string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return errors.New("this image is damaged and is blocked")
	}
	if int64(config.Width)*int64(config.Height) > maxPixels {
		return fmt.Errorf("this image is larger than %d megapixels and is blocked", maxPixels/1_000_000)
	}
	if sniffedType == "image/png" {
		hasTrailingData, err := pngHasTrailingData(file)
		if err != nil || hasTrailingData {
			return errors.New("this PNG has hidden data after the image and is blocked")
		}
	}
	return checkMarkers(path, "this image contains a script or program and is blocked", false, contentMarkers...)
}

// pngHasTrailingData walks the chunks and reports bytes after the final IEND chunk.
func pngHasTrailingData(file *os.File) (bool, error) {
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return false, err
	}
	position := int64(8)
	for position+12 <= size {
		if _, err := file.Seek(position, io.SeekStart); err != nil {
			return false, err
		}
		var header [8]byte
		if _, err := io.ReadFull(file, header[:]); err != nil {
			return false, err
		}
		position += 12 + int64(binary.BigEndian.Uint32(header[:4]))
		if string(header[4:]) == "IEND" {
			return position != size, nil
		}
	}
	return true, nil
}

func checkHiddenZip(path string) error {
	entryCount, isZip, err := zipEntryCount(path)
	if err != nil || !isZip {
		return err
	}
	if entryCount > maxZipEntries {
		return errTooManyEntries
	}
	return checkZip(path, false)
}

// zipEntryCount reads the end-of-central-directory record, so a huge ZIP is rejected before it is loaded.
func zipEntryCount(path string) (count int, isZip bool, err error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return 0, false, err
	}
	tailSize := min(info.Size(), 65557)
	tail := make([]byte, tailSize)
	if _, err := file.ReadAt(tail, info.Size()-tailSize); err != nil && err != io.EOF {
		return 0, false, err
	}
	position := bytes.LastIndex(tail, []byte("PK\x05\x06"))
	if position < 0 || position+22 > len(tail) {
		return 0, false, nil
	}
	count = int(binary.LittleEndian.Uint16(tail[position+10:]))
	if count == 0xFFFF {
		count = maxZipEntries + 1
	}
	return count, true, nil
}

func checkZip(path string, isOfficePackage bool) error {
	entryCount, isZip, err := zipEntryCount(path)
	if err != nil {
		return err
	}
	if !isZip {
		return errors.New("this ZIP is damaged or can't be read")
	}
	if entryCount > maxZipEntries {
		return errTooManyEntries
	}
	reader, err := zip.OpenReader(path)
	if err != nil {
		return errors.New("this ZIP is damaged or can't be read")
	}
	defer reader.Close()

	budget := int64(maxScanBudget)
	var expandedSize uint64
	for _, entry := range reader.File {
		if err := checkZipEntry(entry, isOfficePackage, &budget); err != nil {
			return err
		}
		if entry.UncompressedSize64 > maxZipExpandedSize || expandedSize+entry.UncompressedSize64 > maxZipExpandedSize {
			return errors.New("this ZIP expands to a huge size and may be a zip bomb")
		}
		expandedSize += entry.UncompressedSize64
	}
	return nil
}

// checkZipEntry checks the name and then reads the whole file inside, within the shared scan budget.
func checkZipEntry(entry *zip.File, isOfficePackage bool, budget *int64) error {
	if entry.Flags&0x1 != 0 {
		return errors.New("encrypted ZIP files can't be scanned")
	}
	name := strings.ToLower(strings.ReplaceAll(entry.Name, "\\", "/"))
	hasUnsafePath := strings.HasPrefix(name, "/") || name == ".." || strings.HasPrefix(name, "../") || strings.Contains(name, "/../") || strings.HasSuffix(name, "/..")
	if hasUnsafePath || entry.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("this ZIP contains an unsafe path or link (%s) and is blocked", entry.Name)
	}
	if entry.FileInfo().IsDir() {
		return nil
	}

	extension := Extension(name)
	isPackageImage := isOfficePackage && extension == ".svg" && (strings.Contains(name, "media/") || strings.Contains(name, "pictures/"))
	isEmbeddedBinary := extension == ".bin" && (filepath.Base(name) == "vbaproject.bin" || (isOfficePackage && !strings.Contains(name, "printersettings")))
	isForbidden := blockedExtensions[extension] || unscannableExtensions[extension] || extension == ".zip" || isEmbeddedBinary
	if isForbidden && !isPackageImage {
		return fmt.Errorf("this ZIP contains %s, which can run code or can't be scanned", entry.Name)
	}
	if isOfficePackage {
		for _, folder := range packageFolderMarkers {
			if strings.HasPrefix(name, folder) || strings.Contains(name, "/"+folder) {
				return fmt.Errorf("this ZIP contains %s, which can hold macros or embedded objects", entry.Name)
			}
		}
	}

	markers := contentMarkers
	switch {
	case isPackageImage:
		markers = slices.Concat(contentMarkers, svgMarkers)
	case extension == ".rels":
		markers = slices.Concat(contentMarkers, relationshipMarkers)
	case strings.Contains(name, "externallinks/"):
		markers = slices.Concat(contentMarkers, []string{"<ddelink"})
	case strings.HasPrefix(name, "word/") && extension == ".xml":
		markers = slices.Concat(contentMarkers, []string{"ddeauto"})
	}

	reader, err := entry.Open()
	if err != nil {
		return fmt.Errorf("%s inside this ZIP can't be scanned", entry.Name)
	}
	defer reader.Close()
	head := make([]byte, headSize)
	count, _ := io.ReadFull(reader, head)
	head = head[:count]
	if programReason(head) != "" || isArchive(head) || bytes.HasPrefix(head, []byte("PK\x03\x04")) {
		return fmt.Errorf("%s inside this ZIP is a program or archive and is blocked", entry.Name)
	}
	found, err := scanReader(io.MultiReader(bytes.NewReader(head), &budgetReader{reader: reader, remaining: budget}), false, markers...)
	if err != nil {
		return fmt.Errorf("%s inside this ZIP is too large to scan completely", entry.Name)
	}
	if found != "" {
		return fmt.Errorf("%s inside this ZIP contains active content and is blocked", entry.Name)
	}
	return nil
}

// budgetReader fails once the shared scan budget is used up, which stops zip bombs.
type budgetReader struct {
	reader    io.Reader
	remaining *int64
}

func (limited *budgetReader) Read(buffer []byte) (int, error) {
	count, err := limited.reader.Read(buffer)
	*limited.remaining -= int64(count)
	if *limited.remaining < 0 {
		return count, errTooLarge
	}
	return count, err
}

// programReason names what a file's first bytes show, or returns an empty string.
func programReason(head []byte) string {
	lowered := bytes.ToLower(head)
	switch {
	case isWindowsProgram(head):
		return "this file is a Windows program"
	case bytes.HasPrefix(head, []byte("\x7fELF")), bytes.HasPrefix(head, []byte("\x00asm")),
		bytes.HasPrefix(head, []byte{0xFE, 0xED, 0xFA, 0xCE}), bytes.HasPrefix(head, []byte{0xFE, 0xED, 0xFA, 0xCF}),
		bytes.HasPrefix(head, []byte{0xCE, 0xFA, 0xED, 0xFE}), bytes.HasPrefix(head, []byte{0xCF, 0xFA, 0xED, 0xFE}),
		bytes.HasPrefix(head, []byte{0xCA, 0xFE, 0xBA, 0xBE}):
		return "this file is a program"
	case bytes.HasPrefix(head, []byte("#!")) && len(bytes.TrimLeft(head[2:], " \t")) > 0 && bytes.TrimLeft(head[2:], " \t")[0] == '/':
		return "this file is a script"
	case bytes.HasPrefix(head, []byte{0x4C, 0, 0, 0, 0x01, 0x14, 0x02, 0}):
		return "this file is a Windows shortcut"
	case bytes.HasPrefix(head, []byte("%!PS")):
		return "this file is a PostScript program"
	case bytes.HasPrefix(head, []byte("{\\rtf")):
		return "this RTF file can carry exploits"
	case bytes.HasPrefix(lowered, []byte("[internetshortcut]")):
		return "this file is an internet shortcut"
	}
	return ""
}

// isWindowsProgram checks for the MZ header and the PE header it points to.
func isWindowsProgram(head []byte) bool {
	if len(head) < 64 || !bytes.HasPrefix(head, []byte("MZ")) {
		return false
	}
	peOffset := int(binary.LittleEndian.Uint32(head[0x3C:]))
	if peOffset < 0 || peOffset > 1<<20 {
		return false
	}
	return peOffset+4 > len(head) || bytes.HasPrefix(head[peOffset:], []byte("PE\x00\x00"))
}

func isArchive(head []byte) bool {
	for _, signature := range [][]byte{{'7', 'z', 0xBC, 0xAF, 0x27, 0x1C}, {0xFD, '7', 'z', 'X', 'Z', 0}, {0x28, 0xB5, 0x2F, 0xFD}, []byte("MSCF"), []byte("Rar!"), {0x1F, 0x8B}} {
		if bytes.HasPrefix(head, signature) {
			return true
		}
	}
	isBzip := len(head) > 3 && bytes.HasPrefix(head, []byte("BZh")) && head[3] >= '1' && head[3] <= '9'
	isTar := len(head) > 262 && string(head[257:262]) == "ustar"
	return isBzip || isTar
}

func checkMarkers(path, reason string, ignoreNul bool, markers ...string) error {
	found, err := containsAny(path, ignoreNul, markers...)
	if err != nil {
		return err
	}
	if found != "" {
		return errors.New(reason)
	}
	return nil
}

func containsAny(path string, ignoreNul bool, markers ...string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return scanReader(file, ignoreNul, markers...)
}

// scanReader reads to the end in chunks and matches lowercase markers case-insensitively.
// With ignoreNul it also finds ASCII text saved as UTF-16.
func scanReader(reader io.Reader, ignoreNul bool, markers ...string) (string, error) {
	longest := 0
	for _, marker := range markers {
		longest = max(longest, len(marker))
	}
	buffer := make([]byte, 1<<20)
	var carry []byte
	for {
		count, readErr := reader.Read(buffer)
		lowered := bytes.ToLower(buffer[:count])
		if ignoreNul {
			lowered = bytes.ReplaceAll(lowered, []byte{0}, nil)
		}
		chunk := append(carry, lowered...)
		for _, marker := range markers {
			if bytes.Contains(chunk, []byte(marker)) {
				return marker, nil
			}
		}
		carry = append([]byte(nil), chunk[max(0, len(chunk)-longest+1):]...)
		if readErr == io.EOF {
			return "", nil
		}
		if readErr != nil {
			return "", readErr
		}
	}
}

func readHead(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	head := make([]byte, headSize)
	count, err := io.ReadFull(file, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, err
	}
	return head[:count], nil
}

func toSet(values ...string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
