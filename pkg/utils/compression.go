package utils

import (
	"bytes"
	"io"
	"runtime"
	"sync"

	"github.com/klauspost/compress/flate"
)

// CompressionChunkSize is the amount of data each CPU core compresses at a time.
const CompressionChunkSize = 1 << 20

// Level 7 output is 2% bigger than level 9 but needs a third of the CPU time.
const deflateLevel = 7

var flateWriterPool = sync.Pool{
	New: func() interface{} {
		flateWriter, _ := flate.NewWriter(io.Discard, deflateLevel)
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

// NewParallelDeflateWriter returns a WriteCloser that compresses 1 MB chunks on all CPU cores.
// Each chunk ends on a byte boundary, which makes the joined output one valid deflate stream.
func NewParallelDeflateWriter(output io.Writer) io.WriteCloser {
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
	for len(writer.pendingData) >= CompressionChunkSize {
		chunk := make([]byte, CompressionChunkSize)
		copy(chunk, writer.pendingData)
		writer.pendingData = writer.pendingData[CompressionChunkSize:]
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

// DeflateBytes compresses a small file in one piece.
func DeflateBytes(content []byte) []byte {
	var compressed bytes.Buffer
	flateWriter := flateWriterPool.Get().(*flate.Writer)
	flateWriter.Reset(&compressed)
	flateWriter.Write(content)
	flateWriter.Close()
	flateWriterPool.Put(flateWriter)
	return compressed.Bytes()
}
