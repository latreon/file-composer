package archiver

import (
	"archive/tar"
	"archive/zip"
	"context"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/latreon/file-compressor/pkg/utils"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"golang.org/x/image/draw"
)

// externalToolTimeout stops a damaged or hostile file from keeping Ghostscript, jpegtran or oxipng running forever.
const externalToolTimeout = 2 * time.Minute

// Compress compresses files or directories at sourcePath to destPath using the specified format
func Compress(sourcePath, destPath, format string) error {
	// Check if source exists
	info, err := os.Stat(sourcePath)
	if err != nil {
		return fmt.Errorf("source path error: %w", err)
	}

	// Validate and select compression format
	switch strings.ToLower(format) {
	case "pdf":
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".pdf") {
			return fmt.Errorf("source file must be a PDF for PDF compression")
		}
		return compressPDF(sourcePath, destPath)
	case "png":
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".png") {
			return fmt.Errorf("source file must be a PNG for PNG compression")
		}
		return compressPNG(sourcePath, destPath)
	case "jpg", "jpeg":
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".jpg") && !strings.HasSuffix(strings.ToLower(sourcePath), ".jpeg") {
			return fmt.Errorf("source file must be a JPEG for JPEG compression")
		}
		return compressJPEG(sourcePath, destPath)
	case "zip":
		return compressZip(sourcePath, destPath, info.IsDir())
	case "tar.zst":
		return compressTarZst(sourcePath, destPath, info.IsDir(), nil)
	// TODO: Implement other formats (tar, gz, bz2, xz, 7z)
	default:
		return fmt.Errorf("unsupported compression format: %s", format)
	}
}

// CompressWithProgress compresses files with progress reporting through a ProgressTracker
func CompressWithProgress(sourcePath, destPath, format string, progressTracker *ProgressTracker) error {
	// Check if source exists
	info, err := os.Stat(sourcePath)
	if err != nil {
		return fmt.Errorf("source path error: %w", err)
	}

	// Calculate total size for progress reporting
	var totalSize int64
	if info.IsDir() {
		err := filepath.Walk(sourcePath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				totalSize += info.Size()
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("error calculating total size: %w", err)
		}
	} else {
		totalSize = info.Size()
	}

	// Set total size in progress tracker
	progressTracker.SetTotalSize(totalSize)

	// Validate and select compression format
	switch strings.ToLower(format) {
	case "pdf":
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".pdf") {
			return fmt.Errorf("source file must be a PDF for PDF compression")
		}
		return compressPDF(sourcePath, destPath)
	case "png":
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".png") {
			return fmt.Errorf("source file must be a PNG for PNG compression")
		}
		return compressPNG(sourcePath, destPath)
	case "jpg", "jpeg":
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".jpg") && !strings.HasSuffix(strings.ToLower(sourcePath), ".jpeg") {
			return fmt.Errorf("source file must be a JPEG for JPEG compression")
		}
		return compressJPEG(sourcePath, destPath)
	case "zip":
		return compressZipWithProgress(sourcePath, destPath, info.IsDir(), progressTracker)
	case "tar.zst":
		return compressTarZst(sourcePath, destPath, info.IsDir(), progressTracker)
	// TODO: Implement other formats (tar, gz, bz2, xz, 7z)
	default:
		return fmt.Errorf("unsupported compression format: %s", format)
	}
}

// compressPNG compresses a PNG image with high compression
func compressPNG(sourcePath, destPath string) error {
	// Open the source file
	srcFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	// Decode the PNG image
	img, err := png.Decode(srcFile)
	if err != nil {
		return fmt.Errorf("failed to decode PNG: %w", err)
	}

	// Get original dimensions
	originalBounds := img.Bounds()
	originalWidth := originalBounds.Dx()
	originalHeight := originalBounds.Dy()

	// Calculate new dimensions (reduce to 80% if large enough)
	var newWidth, newHeight int
	if originalWidth > 1000 || originalHeight > 1000 {
		// For large images, reduce more aggressively
		newWidth = originalWidth * 7 / 10
		newHeight = originalHeight * 7 / 10
	} else if originalWidth > 500 || originalHeight > 500 {
		// For medium images, reduce moderately
		newWidth = originalWidth * 8 / 10
		newHeight = originalHeight * 8 / 10
	} else {
		// For small images, don't resize
		newWidth = originalWidth
		newHeight = originalHeight
	}

	// Only resize if dimensions changed
	if newWidth != originalWidth || newHeight != originalHeight {
		// Create a new RGBA image
		dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
		
		// Resize the image using high-quality resampling
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, originalBounds, draw.Over, nil)
		
		// Use the resized image for compression
		img = dst
	}

	// Create the destination file
	dstFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	// Create a PNG encoder with best compression
	encoder := png.Encoder{
		CompressionLevel: png.BestCompression,
	}

	// Encode the image with best compression
	if err := encoder.Encode(dstFile, img); err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}
	if err := dstFile.Close(); err != nil {
		return err
	}

	optimizedPath := destPath + ".optimized"
	keepIfSmaller(destPath, optimizedPath, "oxipng", "-o", "4", "--strip", "safe", "-q", "--out", optimizedPath, destPath)
	return nil
}

// compressJPEG compresses a JPEG image with high compression
func compressJPEG(sourcePath, destPath string) error {
	// Open the source file
	srcFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	// Decode the JPEG image
	img, err := jpeg.Decode(srcFile)
	if err != nil {
		return fmt.Errorf("failed to decode JPEG: %w", err)
	}

	// Get original dimensions
	originalBounds := img.Bounds()
	originalWidth := originalBounds.Dx()
	originalHeight := originalBounds.Dy()

	// Calculate new dimensions (reduce to 80% if large enough)
	var newWidth, newHeight int
	if originalWidth > 1000 || originalHeight > 1000 {
		// For large images, reduce more aggressively
		newWidth = originalWidth * 7 / 10
		newHeight = originalHeight * 7 / 10
	} else if originalWidth > 500 || originalHeight > 500 {
		// For medium images, reduce moderately
		newWidth = originalWidth * 8 / 10
		newHeight = originalHeight * 8 / 10
	} else {
		// For small images, don't resize
		newWidth = originalWidth
		newHeight = originalHeight
	}

	// Only resize if dimensions changed
	if newWidth != originalWidth || newHeight != originalHeight {
		// Create a new RGBA image
		dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
		
		// Resize the image using high-quality resampling
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, originalBounds, draw.Over, nil)
		
		// Use the resized image for compression
		img = dst
	}

	// Create the destination file
	dstFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	// Encode the image with maximum compression (quality 1 for absolute maximum compression)
	options := jpeg.Options{
		Quality: 1, // Lowest quality = highest compression
	}

	if err := jpeg.Encode(dstFile, img, &options); err != nil {
		return fmt.Errorf("failed to encode JPEG: %w", err)
	}
	if err := dstFile.Close(); err != nil {
		return err
	}

	optimizedPath := destPath + ".optimized"
	keepIfSmaller(destPath, optimizedPath, "jpegtran", "-copy", "none", "-optimize", "-progressive", "-outfile", optimizedPath, destPath)
	return nil
}

// keepIfSmaller runs a lossless image optimizer and keeps its output only when it is smaller.
// A missing tool leaves the image as it is, the same as the Ghostscript step for PDFs.
func keepIfSmaller(imagePath, optimizedPath, tool string, arguments ...string) {
	defer os.Remove(optimizedPath)
	ctx, cancel := context.WithTimeout(context.Background(), externalToolTimeout)
	defer cancel()
	if exec.CommandContext(ctx, tool, arguments...).Run() != nil {
		return
	}
	originalInfo, originalErr := os.Stat(imagePath)
	optimizedInfo, optimizedErr := os.Stat(optimizedPath)
	if originalErr == nil && optimizedErr == nil && optimizedInfo.Size() > 0 && optimizedInfo.Size() < originalInfo.Size() {
		os.Rename(optimizedPath, imagePath)
	}
}

// compressPDF compresses a PDF file with extreme compression
func compressPDF(sourcePath, destPath string) error {
	// Create temporary files for multi-stage optimization
	tempFile1 := destPath + ".temp1"
	tempDir := destPath + ".tempdir"
	defer os.Remove(tempFile1) // Clean up when done
	defer os.RemoveAll(tempDir) // Clean up temp directory when done
	
	var err error
	
	// Try using Ghostscript for better compression
	ghostscriptContext, cancelGhostscript := context.WithTimeout(context.Background(), externalToolTimeout)
	defer cancelGhostscript()
	cmd := exec.CommandContext(ghostscriptContext, "gs",
		"-dSAFER",
		"-sDEVICE=pdfwrite",
		"-dPDFSETTINGS=/screen", // Options: /screen (72dpi), /ebook (150dpi), /printer (300dpi), /prepress (300dpi+)
		"-dCompatibilityLevel=1.4",
		"-dNOPAUSE",
		"-dQUIET",
		"-dBATCH",
		"-dColorImageDownsampleType=/Bicubic",
		"-dColorImageResolution=72",
		"-dGrayImageDownsampleType=/Bicubic",
		"-dGrayImageResolution=72",
		"-dMonoImageDownsampleType=/Bicubic", 
		"-dMonoImageResolution=72",
		"-sOutputFile="+destPath,
		sourcePath)
	
	// Try Ghostscript first
	err = cmd.Run()
	if err == nil {
		// Ghostscript succeeded
		return nil
	}
	
	// Ghostscript not available or failed, create temp directory for processing with pdfcpu
	err = os.MkdirAll(tempDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}

	// Stage 1: Extract and optimize images
	// Extract images from PDF (if possible)
	err = api.ExtractImagesFile(sourcePath, tempDir, nil, nil)
	if err != nil {
		// If image extraction fails, just proceed with regular optimization
		fmt.Printf("Warning: Image extraction failed, proceeding with standard optimization: %v\n", err)
	} else {
		// Recompress all extracted images with high compression
		err = filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			
			// Skip directories
			if info.IsDir() {
				return nil
			}
			
			ext := strings.ToLower(filepath.Ext(path))
			switch ext {
			case ".jpg", ".jpeg":
				// Compress JPEG with quality 1
				return compressJPEG(path, path)
			case ".png":
				// Compress PNG with maximum compression
				return compressPNG(path, path)
			}
			
			return nil
		})
		
		if err != nil {
			fmt.Printf("Warning: Image recompression failed: %v\n", err)
		}
	}

	// Create a configuration with maximum compression settings
	conf := model.NewDefaultConfiguration()
	
	// Enable PDF 1.5 features for better compression
	conf.Reader15 = true
	conf.WriteObjectStream = true
	conf.WriteXRefStream = true
	
	// Stage 2: Apply optimization
	err = api.OptimizeFile(sourcePath, tempFile1, conf)
	if err != nil {
		return fmt.Errorf("failed PDF compression: %w", err)
	}
	
	// Stage 3: Convert to PDF 1.5 for better compression
	finalConf := model.NewDefaultConfiguration()
	finalConf.Reader15 = true
	finalConf.WriteObjectStream = true
	finalConf.WriteXRefStream = true
	
	// Apply final optimization
	err = api.OptimizeFile(tempFile1, destPath, finalConf)
	if err != nil {
		return fmt.Errorf("failed final PDF optimization: %w", err)
	}

	return nil
}

// compressZip compresses files or directories into a ZIP archive
func compressZip(sourcePath, destPath string, isDir bool) error {
	files, err := listSourceFiles(sourcePath, isDir)
	if err != nil {
		return fmt.Errorf("error walking directory: %w", err)
	}

	zipFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create ZIP file: %w", err)
	}
	defer zipFile.Close()

	if err := writeZip(zipFile, files); err != nil {
		return err
	}
	return zipFile.Close()
}

// compressZipWithProgress compresses files using the ZIP format with progress reporting
func compressZipWithProgress(sourcePath, destPath string, isDir bool, progressTracker *ProgressTracker) error {
	files, err := listSourceFiles(sourcePath, isDir)
	if err != nil {
		return fmt.Errorf("error walking directory: %w", err)
	}

	dest, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dest.Close()

	if err := writeZip(NewProgressWriter(dest, progressTracker), files); err != nil {
		return err
	}
	if err := dest.Close(); err != nil {
		return err
	}

	progressTracker.SetComplete()
	return nil
}

type sourceFile struct {
	path string
	name string
	info os.FileInfo
}

// listSourceFiles returns every regular file to archive, named relative to sourcePath.
func listSourceFiles(sourcePath string, isDir bool) ([]sourceFile, error) {
	if !isDir {
		info, err := os.Stat(sourcePath)
		if err != nil {
			return nil, err
		}
		return []sourceFile{{path: sourcePath, name: filepath.Base(sourcePath), info: info}}, nil
	}

	var files []sourceFile
	err := filepath.Walk(sourcePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Archives store the target of a symlink, the same as opening the path does.
		if info.Mode()&os.ModeSymlink != 0 {
			if info, err = os.Stat(path); err != nil {
				return err
			}
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		relPath, err := filepath.Rel(sourcePath, path)
		if err != nil {
			return err
		}
		files = append(files, sourceFile{path: path, name: filepath.ToSlash(relPath), info: info})
		return nil
	})
	return files, err
}

// Compressing these again costs CPU time and saves almost nothing.
var alreadyCompressedExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".heic": true, ".avif": true,
	".mp3": true, ".aac": true, ".m4a": true, ".ogg": true, ".opus": true, ".flac": true,
	".mp4": true, ".m4v": true, ".mov": true, ".mkv": true, ".webm": true, ".avi": true,
	".zip": true, ".gz": true, ".tgz": true, ".bz2": true, ".xz": true, ".zst": true, ".7z": true, ".rar": true,
	".docx": true, ".xlsx": true, ".pptx": true, ".jar": true, ".apk": true, ".woff2": true,
}

func isAlreadyCompressed(name string) bool {
	return alreadyCompressedExtensions[strings.ToLower(filepath.Ext(name))]
}

type compressedEntry struct {
	header  *zip.FileHeader
	content []byte
	err     error
}

// writeZip compresses small files on all CPU cores ahead of the writer and streams large files
// through the parallel deflate writer, keeping the original file order.
func writeZip(output io.Writer, files []sourceFile) error {
	zipWriter := zip.NewWriter(output)
	zipWriter.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return utils.NewParallelDeflateWriter(out), nil
	})

	orderedEntries := make(chan chan compressedEntry, runtime.NumCPU()*4)
	stopProducer := make(chan struct{})
	defer close(stopProducer)
	go func() {
		defer close(orderedEntries)
		for _, file := range files {
			var entryChannel chan compressedEntry
			if file.info.Size() < utils.CompressionChunkSize {
				entryChannel = make(chan compressedEntry, 1)
				go func(file sourceFile) { entryChannel <- compressSmallFile(file) }(file)
			}
			select {
			case orderedEntries <- entryChannel:
			case <-stopProducer:
				return
			}
		}
	}()

	for _, file := range files {
		entryChannel := <-orderedEntries
		if entryChannel == nil {
			if err := addLargeFileToZip(zipWriter, file); err != nil {
				return err
			}
			continue
		}
		entry := <-entryChannel
		if entry.err != nil {
			return entry.err
		}
		entryWriter, err := zipWriter.CreateRaw(entry.header)
		if err != nil {
			return fmt.Errorf("failed to create zip header: %w", err)
		}
		if _, err := entryWriter.Write(entry.content); err != nil {
			return fmt.Errorf("failed to write file to zip: %w", err)
		}
	}

	if err := zipWriter.Close(); err != nil {
		return fmt.Errorf("failed to finish zip: %w", err)
	}
	return nil
}

// compressSmallFile reads and compresses one file in memory, keeping it uncompressed when that is smaller.
func compressSmallFile(file sourceFile) compressedEntry {
	content, err := os.ReadFile(file.path)
	if err != nil {
		return compressedEntry{err: fmt.Errorf("failed to open file %s: %w", file.path, err)}
	}
	header, err := zip.FileInfoHeader(file.info)
	if err != nil {
		return compressedEntry{err: fmt.Errorf("failed to create zip header: %w", err)}
	}
	header.Name = file.name
	header.CRC32 = crc32.ChecksumIEEE(content)
	header.UncompressedSize64 = uint64(len(content))
	header.Method = zip.Store
	if !isAlreadyCompressed(file.name) {
		if compressed := utils.DeflateBytes(content); len(compressed) < len(content) {
			header.Method = zip.Deflate
			content = compressed
		}
	}
	header.CompressedSize64 = uint64(len(content))
	return compressedEntry{header: header, content: content}
}

func addLargeFileToZip(zipWriter *zip.Writer, file sourceFile) error {
	header, err := zip.FileInfoHeader(file.info)
	if err != nil {
		return fmt.Errorf("failed to create zip header: %w", err)
	}
	header.Name = file.name
	header.Method = zip.Deflate
	if isAlreadyCompressed(file.name) {
		header.Method = zip.Store
	}

	entryWriter, err := zipWriter.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("failed to create zip header: %w", err)
	}
	source, err := os.Open(file.path)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", file.path, err)
	}
	defer source.Close()
	if _, err := io.Copy(entryWriter, source); err != nil {
		return fmt.Errorf("failed to write file to zip: %w", err)
	}
	return nil
}

// compressTarZst packs all files into one zstd stream, which finds repeated content across files.
func compressTarZst(sourcePath, destPath string, isDir bool, progressTracker *ProgressTracker) error {
	files, err := listSourceFiles(sourcePath, isDir)
	if err != nil {
		return fmt.Errorf("error walking directory: %w", err)
	}

	dest, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dest.Close()

	var output io.Writer = dest
	if progressTracker != nil {
		output = NewProgressWriter(dest, progressTracker)
	}
	// A 64 MB window stays within the default limit of the zstd command line tool.
	encoder, err := zstd.NewWriter(output, zstd.WithEncoderLevel(zstd.SpeedBestCompression), zstd.WithWindowSize(64<<20))
	if err != nil {
		return fmt.Errorf("failed to create zstd encoder: %w", err)
	}
	tarWriter := tar.NewWriter(encoder)

	for _, file := range files {
		if err := addFileToTar(tarWriter, file); err != nil {
			encoder.Close()
			return err
		}
	}
	if err := tarWriter.Close(); err != nil {
		return fmt.Errorf("failed to finish tar: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("failed to finish zstd stream: %w", err)
	}
	if err := dest.Close(); err != nil {
		return err
	}

	if progressTracker != nil {
		progressTracker.SetComplete()
	}
	return nil
}

func addFileToTar(tarWriter *tar.Writer, file sourceFile) error {
	header, err := tar.FileInfoHeader(file.info, "")
	if err != nil {
		return fmt.Errorf("failed to create tar header: %w", err)
	}
	header.Name = file.name

	source, err := os.Open(file.path)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", file.path, err)
	}
	defer source.Close()

	if err := tarWriter.WriteHeader(header); err != nil {
		return fmt.Errorf("failed to write tar header: %w", err)
	}
	if _, err := io.Copy(tarWriter, source); err != nil {
		return fmt.Errorf("failed to write file to tar: %w", err)
	}
	return nil
}

// addFileToZip adds a file to the zip archive
func addFileToZip(zipWriter *zip.Writer, filePath, zipPath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	// Get file info for header
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	// Create zip header
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return fmt.Errorf("failed to create zip header: %w", err)
	}

	// Use the provided zip path for the header name
	header.Name = zipPath
	// Use best compression
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("failed to create zip header: %w", err)
	}

	_, err = io.Copy(writer, file)
	if err != nil {
		return fmt.Errorf("failed to write file to zip: %w", err)
	}

	return nil
}

// Extract extracts the archive at sourcePath to destPath
func Extract(sourcePath, destPath string) error {
	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(destPath, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Determine archive type based on file extension
	ext := strings.ToLower(filepath.Ext(sourcePath))
	switch ext {
	case ".zip":
		return extractZip(sourcePath, destPath)
	case ".zst":
		return extractTarZst(sourcePath, destPath, nil)
	// TODO: Implement other formats (tar, gz, bz2, xz, 7z)
	default:
		return fmt.Errorf("unsupported archive format: %s", ext)
	}
}

// extractZip extracts a ZIP archive
func extractZip(sourcePath, destPath string) error {
	// Open the zip file
	reader, err := zip.OpenReader(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open zip file: %w", err)
	}
	defer reader.Close()

	// Calculate total uncompressed size for progress tracking
	var totalSize int64
	for _, file := range reader.File {
		totalSize += int64(file.UncompressedSize64)
	}

	// Create a progress tracker (doesn't use a writer directly)
	progress := utils.NewProgressWriter(io.Discard, totalSize, "Extracting")
	defer progress.Complete()

	// Extract each file
	for _, file := range reader.File {
		err := extractZipFileWithProgress(file, destPath, progress)
		if err != nil {
			return err
		}
	}

	return nil
}

// extractZipFileWithProgress extracts a single file from a ZIP archive with progress tracking
func extractZipFileWithProgress(file *zip.File, destPath string, progress *utils.ProgressWriter) error {
	// Prepare full path for extraction
	filePath := filepath.Join(destPath, file.Name)

	// Check for zip slip vulnerability (traversal attack)
	if !strings.HasPrefix(filePath, filepath.Clean(destPath)+string(os.PathSeparator)) {
		return fmt.Errorf("illegal file path: %s", filePath)
	}

	// Create directory tree
	if file.FileInfo().IsDir() {
		if err := os.MkdirAll(filePath, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
		return nil
	}

	// Create the directory tree for the file
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create directory structure: %w", err)
	}

	// Create the file
	outFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	// Open the file inside the archive
	inFile, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file in archive: %w", err)
	}
	defer inFile.Close()

	// Copy contents with progress tracking
	buffer := make([]byte, 32*1024) // 32KB buffer
	for {
		bytesRead, err := inFile.Read(buffer)
		if err != nil && err != io.EOF {
			return fmt.Errorf("failed to read from archive: %w", err)
		}

		if bytesRead > 0 {
			_, err := outFile.Write(buffer[:bytesRead])
			if err != nil {
				return fmt.Errorf("failed to write to file: %w", err)
			}

			// Update progress
			progress.BytesWritten += int64(bytesRead)
			progress.DisplayProgress()
		}

		if err == io.EOF {
			break
		}
	}

	// Restore file permissions
	if err := os.Chmod(filePath, file.Mode()); err != nil {
		return fmt.Errorf("failed to set file permissions: %w", err)
	}

	return nil
}

// ExtractWithProgress extracts an archive with progress reporting
func ExtractWithProgress(sourcePath, destPath string, progressTracker *ProgressTracker) error {
	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(destPath, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Determine archive type based on file extension
	ext := strings.ToLower(filepath.Ext(sourcePath))
	switch ext {
	case ".zip":
		return extractZipWithProgress(sourcePath, destPath, progressTracker)
	case ".zst":
		return extractTarZst(sourcePath, destPath, progressTracker)
	// TODO: Implement other formats (tar, gz, bz2, xz, 7z)
	default:
		return fmt.Errorf("unsupported archive format: %s", ext)
	}
}

// extractZipWithProgress extracts a ZIP archive with progress reporting
func extractZipWithProgress(sourcePath, destPath string, progressTracker *ProgressTracker) error {
	// Open the zip file
	reader, err := zip.OpenReader(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open zip file: %w", err)
	}
	defer reader.Close()

	// Calculate total uncompressed size for progress tracking
	var totalSize int64
	for _, file := range reader.File {
		totalSize += int64(file.UncompressedSize64)
	}

	// Set total size in progress tracker
	progressTracker.SetTotalSize(totalSize)

	// Extract each file
	for _, file := range reader.File {
		err := extractZipFileWithProgressTracker(file, destPath, progressTracker)
		if err != nil {
			return err
		}
	}

	// Mark progress as complete
	progressTracker.SetComplete()

	return nil
}

// extractZipFileWithProgressTracker extracts a single file from a ZIP archive with progress tracking
func extractZipFileWithProgressTracker(file *zip.File, destPath string, progressTracker *ProgressTracker) error {
	// Prepare full path for extraction
	filePath := filepath.Join(destPath, file.Name)

	// Check for zip slip vulnerability (traversal attack)
	if !strings.HasPrefix(filePath, filepath.Clean(destPath)+string(os.PathSeparator)) {
		return fmt.Errorf("illegal file path: %s", filePath)
	}

	// Create directory tree
	if file.FileInfo().IsDir() {
		if err := os.MkdirAll(filePath, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
		return nil
	}

	// Create the directory tree for the file
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create directory structure: %w", err)
	}

	// Create the file
	outFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	// Open the file inside the archive
	inFile, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file in archive: %w", err)
	}
	defer inFile.Close()

	// Copy contents with progress tracking
	buffer := make([]byte, 32*1024) // 32KB buffer
	for {
		bytesRead, err := inFile.Read(buffer)
		if err != nil && err != io.EOF {
			return fmt.Errorf("failed to read from archive: %w", err)
		}

		if bytesRead > 0 {
			_, err := outFile.Write(buffer[:bytesRead])
			if err != nil {
				return fmt.Errorf("failed to write to file: %w", err)
			}

			// Update progress
			progressTracker.AddProgress(int64(bytesRead))
		}

		if err == io.EOF {
			break
		}
	}

	// Restore file permissions
	if err := os.Chmod(filePath, file.Mode()); err != nil {
		return fmt.Errorf("failed to set file permissions: %w", err)
	}

	return nil
}

type progressReader struct {
	reader          io.Reader
	progressTracker *ProgressTracker
}

func (progress *progressReader) Read(buffer []byte) (int, error) {
	bytesRead, err := progress.reader.Read(buffer)
	progress.progressTracker.AddProgress(int64(bytesRead))
	return bytesRead, err
}

// extractTarZst extracts a .tar.zst archive, reporting progress as compressed bytes read.
func extractTarZst(sourcePath, destPath string, progressTracker *ProgressTracker) error {
	source, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer source.Close()

	var input io.Reader = source
	if progressTracker != nil {
		info, err := source.Stat()
		if err != nil {
			return fmt.Errorf("failed to get file info: %w", err)
		}
		progressTracker.SetTotalSize(info.Size())
		input = &progressReader{reader: source, progressTracker: progressTracker}
	}

	decoder, err := zstd.NewReader(input)
	if err != nil {
		return fmt.Errorf("failed to open zstd stream: %w", err)
	}
	defer decoder.Close()

	tarReader := tar.NewReader(decoder)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read from archive: %w", err)
		}

		filePath := filepath.Join(destPath, header.Name)
		if !strings.HasPrefix(filePath, filepath.Clean(destPath)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", filePath)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(filePath, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
		case tar.TypeReg:
			if err := extractTarFile(tarReader, filePath, header.FileInfo().Mode()); err != nil {
				return err
			}
		}
	}

	if progressTracker != nil {
		progressTracker.SetComplete()
	}
	return nil
}

func extractTarFile(tarReader *tar.Reader, filePath string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create directory structure: %w", err)
	}
	outFile, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()
	if _, err := io.Copy(outFile, tarReader); err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}
	return outFile.Close()
}
