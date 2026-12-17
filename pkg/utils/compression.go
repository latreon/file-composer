package utils

import (
	"bytes"
	"io"
	"runtime"
	"sync"

	"github.com/klauspost/compress/flate"
)

const compressionChunkSize = 1 << 20

var flateWriterPool = sync.Pool{
	New: func() interface{} {
		flateWriter, _ := flate.NewWriter(io.Discard, flate.BestCompression)
		return flateWriter
	},
}

type parallelFlateWriter struct {
	output       io.Writer
	pendingData  []byte
	orderedQueue chan chan []byte
	writerDone   chan struct{}
	writeError   error
}

// NewMaxCompressionWriter returns a WriteCloser that compresses 1 MB chunks on all CPU cores at maximum level.
// Each chunk ends on a byte boundary, so the joined output is one valid deflate stream.
func NewMaxCompressionWriter(output io.Writer) io.WriteCloser {
	writer := &parallelFlateWriter{
		output:       output,
		orderedQueue: make(chan chan []byte, runtime.NumCPU()),
		writerDone:   make(chan struct{}),
	}
	go writer.writeInOrder()
	return writer
}

func (writer *parallelFlateWriter) writeInOrder() {
	defer close(writer.writerDone)
	for resultChannel := range writer.orderedQueue {
		compressed := <-resultChannel
		if writer.writeError == nil {
			_, writer.writeError = writer.output.Write(compressed)
		}
	}
}

func (writer *parallelFlateWriter) compressChunk(chunk []byte, isFinal bool) {
	resultChannel := make(chan []byte, 1)
	writer.orderedQueue <- resultChannel
	go func() {
		var compressed bytes.Buffer
		flateWriter := flateWriterPool.Get().(*flate.Writer)
		flateWriter.Reset(&compressed)
		flateWriter.Write(chunk)
		if isFinal {
			flateWriter.Close()
		} else {
			flateWriter.Flush()
		}
		flateWriterPool.Put(flateWriter)
		resultChannel <- compressed.Bytes()
	}()
}

func (writer *parallelFlateWriter) Write(data []byte) (int, error) {
	writer.pendingData = append(writer.pendingData, data...)
	for len(writer.pendingData) >= compressionChunkSize {
		chunk := make([]byte, compressionChunkSize)
		copy(chunk, writer.pendingData)
		writer.pendingData = writer.pendingData[compressionChunkSize:]
		writer.compressChunk(chunk, false)
	}
	return len(data), nil
}

func (writer *parallelFlateWriter) Close() error {
	writer.compressChunk(writer.pendingData, true)
	close(writer.orderedQueue)
	<-writer.writerDone
	return writer.writeError
}
