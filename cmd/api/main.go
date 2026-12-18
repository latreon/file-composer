package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/latreon/file-compressor/pkg/archiver"
	"github.com/latreon/file-compressor/pkg/scan"
	"github.com/rs/cors"
)

// Configuration
const (
	uploadDir       = "./uploads"
	compressedDir   = "./compressed"
	maxUploadSize   = 1024 * 1024 * 100 // 100MB
	serverPort      = 8080
	cleanupInterval = 1 * time.Hour // Cleanup uploaded files after 1 hour

	maxConcurrentJobs = 2
	jobWaitTimeout    = 30 * time.Second
)

// jobSlots limits how many files are scanned and compressed at once on a small server.
var jobSlots = make(chan struct{}, maxConcurrentJobs)

type CompressResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message,omitempty"`
	DownloadLink string `json:"downloadLink,omitempty"`
	OutputSize   int64  `json:"outputSize,omitempty"`
	InputSize    int64  `json:"inputSize,omitempty"`
}

// Progress structure for websocket updates
type ProgressUpdate struct {
	Percentage float64 `json:"percentage"`
	Stage      string  `json:"stage"`
	FileName   string  `json:"fileName"`
}

func main() {
	// Ensure upload and compressed directories exist
	ensureDirectories()

	// Start cleanup routine
	go cleanupRoutine()

	// Create router and add routes
	r := mux.NewRouter()

	// API routes
	r.HandleFunc("/api/compress", handleCompressFile).Methods("POST")
	r.HandleFunc("/api/formats", handleGetFormats).Methods("GET")
	r.HandleFunc("/download/{filename}", handleDownload).Methods("GET")

	// Serve the Next.js app later (if we want to serve it from the same Go server)
	// r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web-ui/out")))

	// Apply CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})
	handler := c.Handler(r)

	// Start server
	fmt.Printf("API server running at http://localhost:%d\n", serverPort)
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", serverPort),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       5 * time.Minute,
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    1 << 16,
	}
	log.Fatal(server.ListenAndServe())
}

// ensureDirectories creates necessary directories if they don't exist
func ensureDirectories() {
	log.Println("Creating necessary directories...")

	// Create upload directory
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("Could not create upload directory: %v", err)
	}
	absUploadPath, err := filepath.Abs(uploadDir)
	if err != nil {
		log.Fatalf("Could not get absolute path for upload directory: %v", err)
	}
	log.Printf("Upload directory created at: %s", absUploadPath)

	// Create compressed directory
	if err := os.MkdirAll(compressedDir, 0755); err != nil {
		log.Fatalf("Could not create compressed directory: %v", err)
	}
	absCompressedPath, err := filepath.Abs(compressedDir)
	if err != nil {
		log.Fatalf("Could not get absolute path for compressed directory: %v", err)
	}
	log.Printf("Compressed directory created at: %s", absCompressedPath)

	// Verify write permissions
	testUploadPath := filepath.Join(uploadDir, "test_write_permissions.txt")
	testFile, err := os.Create(testUploadPath)
	if err != nil {
		log.Fatalf("Could not write to upload directory: %v", err)
	}
	testFile.Close()
	os.Remove(testUploadPath)

	testCompressedPath := filepath.Join(compressedDir, "test_write_permissions.txt")
	testFile, err = os.Create(testCompressedPath)
	if err != nil {
		log.Fatalf("Could not write to compressed directory: %v", err)
	}
	testFile.Close()
	os.Remove(testCompressedPath)

	log.Println("Directories created and write permissions verified successfully")
}

// cleanupRoutine periodically removes old files
func cleanupRoutine() {
	for {
		time.Sleep(cleanupInterval)
		cleanup()
	}
}

// cleanup removes files older than the cleanup interval
func cleanup() {
	removeOldFiles(uploadDir)
	removeOldFiles(compressedDir)
}

// removeOldFiles deletes files older than the cleanup interval
func removeOldFiles(dir string) {
	cutoff := time.Now().Add(-cleanupInterval)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.ModTime().Before(cutoff) {
			if err := os.Remove(path); err != nil {
				log.Printf("Error removing old file %s: %v", path, err)
			} else {
				log.Printf("Removed old file: %s", path)
			}
		}
		return nil
	})

	if err != nil {
		log.Printf("Error walking directory %s: %v", dir, err)
	}
}

// handleGetFormats returns the supported compression formats
func handleGetFormats(w http.ResponseWriter, r *http.Request) {
	formats := []string{"pdf", "zip", "tar.zst", "png", "jpg", "jpeg"}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"formats": formats,
	})
}

// handleCompressFile compresses an uploaded file
func handleCompressFile(w http.ResponseWriter, r *http.Request) {
	// Set JSON content type
	w.Header().Set("Content-Type", "application/json")

	// Enforce size limit
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	multipartReader, err := r.MultipartReader()
	if err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("File too large or invalid form: %v", err))
		return
	}

	// Stream the upload straight to disk instead of buffering it in memory first
	token := newToken()
	var uploadPath, uploadFilename string
	var inputSize int64
	for {
		part, err := multipartReader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error parsing multipart form: %v", err)
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("File too large or invalid form: %v", err))
			return
		}

		switch part.FormName() {
		case "file":
			if uploadPath != "" {
				os.Remove(uploadPath)
				respondWithError(w, http.StatusBadRequest, "Upload one file at a time")
				return
			}
			uploadFilename = part.FileName()
			uploadPath = filepath.Join(uploadDir, token+"_"+safeFilename(uploadFilename))
			inputSize, err = saveUpload(uploadPath, part)
			if err != nil {
				os.Remove(uploadPath)
				log.Printf("Error saving uploaded file: %v", err)
				respondWithError(w, http.StatusBadRequest, "Error saving the file")
				return
			}
		}
	}

	if uploadPath == "" {
		respondWithError(w, http.StatusBadRequest, "Error retrieving the file: no file uploaded")
		return
	}

	defer os.Remove(uploadPath)

	select {
	case jobSlots <- struct{}{}:
		defer func() { <-jobSlots }()
	case <-time.After(jobWaitTimeout):
		respondWithError(w, http.StatusServiceUnavailable, "The server is busy. Try again in a minute.")
		return
	}

	if err := scan.Check(uploadPath, uploadFilename); err != nil {
		log.Printf("Blocked upload %s: %v", uploadFilename, err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	format := outputFormat(uploadFilename)
	log.Printf("Using compression format: %s", format)

	log.Printf("Received file: %s (%d bytes)", uploadFilename, inputSize)

	// Generate output filename with "compressed" prefix
	safeName := safeFilename(uploadFilename)
	baseName := strings.TrimSuffix(safeName, filepath.Ext(safeName))
	outputFilename := fmt.Sprintf("%s_%s_compressed.%s", token, baseName, format)
	outputPath := filepath.Join(compressedDir, outputFilename)

	// Create progress tracker
	progressTracker := archiver.NewProgressCallback(func(bytesWritten, totalSize int64) {
		if totalSize > 0 {
			percentage := float64(bytesWritten) / float64(totalSize) * 100
			log.Printf("Compression progress: %.2f%% (%d/%d bytes)", percentage, bytesWritten, totalSize)
		}
	})

	// Compress the file
	log.Printf("Compressing file from %s to %s with format %s", uploadPath, outputPath, format)
	err = archiver.CompressWithProgress(uploadPath, outputPath, format, progressTracker)
	if err != nil {
		log.Printf("Error compressing file: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Compression failed. The file may be damaged or unsupported.")
		return
	}

	// Get the compressed file size
	compressedInfo, err := os.Stat(outputPath)
	if err != nil {
		log.Printf("Error reading compressed file info: %v", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error reading compressed file info: %v", err))
		return
	}
	outputSize := compressedInfo.Size()

	log.Printf("Successfully compressed %s to %s. Original: %d bytes, Compressed: %d bytes",
		uploadFilename, outputPath, inputSize, outputSize)

	// Create download link
	downloadLink := fmt.Sprintf("/download/%s", outputFilename)

	// Return success response
	resp := CompressResponse{
		Success:      true,
		Message:      "File compressed successfully",
		DownloadLink: downloadLink,
		InputSize:    inputSize,
		OutputSize:   outputSize,
	}

	json.NewEncoder(w).Encode(resp)
}

// outputFormat keeps PDF, PNG, JPG and ZIP files in their own format and zips everything else.
func outputFormat(filename string) string {
	switch extension := scan.Extension(filename); extension {
	case ".pdf", ".png", ".jpg", ".jpeg", ".zip":
		return extension[1:]
	}
	return "zip"
}

// safeFilename keeps only letters, digits, dot, dash and underscore, so a name can't break paths, links or headers.
func safeFilename(name string) string {
	var builder strings.Builder
	for _, character := range name {
		if isSafeCharacter(character) {
			builder.WriteRune(character)
		} else {
			builder.WriteByte('_')
		}
	}
	safe := strings.TrimLeft(builder.String(), ".")
	if len(safe) > 100 {
		safe = safe[len(safe)-100:]
	}
	if safe == "" {
		return "file"
	}
	return safe
}

func isSafeCharacter(character rune) bool {
	return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '.' || character == '-' || character == '_'
}

// newToken returns a random name prefix, which keeps download links impossible to guess.
func newToken() string {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		log.Fatalf("Could not read random bytes: %v", err)
	}
	return hex.EncodeToString(randomBytes)
}

// saveUpload writes an uploaded file part to disk and returns its size
func saveUpload(uploadPath string, source io.Reader) (int64, error) {
	outFile, err := os.Create(uploadPath)
	if err != nil {
		return 0, err
	}
	defer outFile.Close()

	size, err := io.Copy(outFile, source)
	if err != nil {
		return size, err
	}
	return size, outFile.Close()
}

// handleDownload serves a compressed file for download
func handleDownload(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	// Validate filename to prevent directory traversal
	if filepath.Base(filename) != filename || strings.IndexFunc(filename, func(character rune) bool { return !isSafeCharacter(character) }) >= 0 {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join(compressedDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Set appropriate headers for download
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/octet-stream")

	http.ServeFile(w, r, filePath)
}

// respondWithError sends an error response in JSON format
func respondWithError(w http.ResponseWriter, code int, message string) {
	resp := CompressResponse{
		Success: false,
		Message: message,
	}

	w.WriteHeader(code)
	json.NewEncoder(w).Encode(resp)
}
