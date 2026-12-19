package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleDownload(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(compressedDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(compressedDir, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compressedDir, "sample.zip"), []byte("zipbytes"), 0644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		filename string
		wantCode int
		wantBody string
	}{
		{name: "dot rejected", filename: ".", wantCode: http.StatusBadRequest},
		{name: "dotdot rejected", filename: "..", wantCode: http.StatusBadRequest},
		{name: "slash rejected", filename: "a/b", wantCode: http.StatusBadRequest},
		{name: "directory rejected", filename: "subdir", wantCode: http.StatusNotFound},
		{name: "missing file", filename: "missing.zip", wantCode: http.StatusNotFound},
		{name: "valid file", filename: "sample.zip", wantCode: http.StatusOK, wantBody: "zipbytes"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/download/"+tc.filename, nil)
			req = mux.SetURLVars(req, map[string]string{"filename": tc.filename})
			rec := httptest.NewRecorder()
			handleDownload(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body=%q)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantBody != "" {
				if rec.Body.String() != tc.wantBody {
					t.Fatalf("body = %q, want %q", rec.Body.String(), tc.wantBody)
				}
				if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
					t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
				}
			}
		})
	}
}
