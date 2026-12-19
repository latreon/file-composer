package archiver

import (
	"archive/tar"
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func writeTestZip(t *testing.T, zipPath string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func writeTestTarZst(t *testing.T, tarZstPath string, entries []struct {
	name    string
	content string
	isDir   bool
}) {
	t.Helper()
	f, err := os.Create(tarZstPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	zw, err := zstd.NewWriter(f)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(zw)

	for _, e := range entries {
		hdr := &tar.Header{
			Name: e.name,
			Mode: 0644,
			Size: int64(len(e.content)),
		}
		if e.isDir {
			hdr.Typeflag = tar.TypeDir
			hdr.Mode = 0755
			hdr.Size = 0
		} else {
			hdr.Typeflag = tar.TypeReg
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if !e.isDir {
			if _, err := tw.Write([]byte(e.content)); err != nil {
				t.Fatal(err)
			}
		}
	}

	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "ok.zip")
	writeTestZip(t, zipPath, map[string]string{"nested/hello.txt": "hello"})

	dest := filepath.Join(dir, "out")
	if err := Extract(zipPath, dest); err != nil {
		t.Fatalf("Extract valid zip failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "nested", "hello.txt"))
	if err != nil || string(got) != "hello" {
		t.Fatalf("extracted content = %q, err = %v", got, err)
	}

	slipZip := filepath.Join(dir, "slip.zip")
	writeTestZip(t, slipZip, map[string]string{"../evil.txt": "bad"})
	err = Extract(slipZip, filepath.Join(dir, "slip-out"))
	if err == nil || !strings.Contains(err.Error(), "illegal file path") {
		t.Fatalf("expected illegal file path error, got: %v", err)
	}
}

func TestExtractTarZst(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "ok.tar.zst")
	writeTestTarZst(t, archivePath, []struct {
		name    string
		content string
		isDir   bool
	}{
		{name: ".", isDir: true},
		{name: "sub", isDir: true},
		{name: "sub/data.txt", content: "payload"},
	})

	dest := filepath.Join(dir, "out")
	if err := Extract(archivePath, dest); err != nil {
		t.Fatalf("Extract valid tar.zst with root '.' failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "sub", "data.txt"))
	if err != nil || string(got) != "payload" {
		t.Fatalf("extracted content = %q, err = %v", got, err)
	}

	slipArchive := filepath.Join(dir, "slip.tar.zst")
	writeTestTarZst(t, slipArchive, []struct {
		name    string
		content string
		isDir   bool
	}{
		{name: "../evil.txt", content: "bad"},
	})
	err = Extract(slipArchive, filepath.Join(dir, "slip-out"))
	if err == nil || !strings.Contains(err.Error(), "illegal file path") {
		t.Fatalf("expected illegal file path error, got: %v", err)
	}
}

func TestCompressWithNilProgress(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "data.txt")
	if err := os.WriteFile(src, []byte("compressible text data "), 0644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "out.zip")
	if err := CompressWithProgress(src, dst, "zip", nil); err != nil {
		t.Fatalf("CompressWithProgress with nil tracker failed: %v", err)
	}
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("expected output zip %s: %v", dst, err)
	}
}
