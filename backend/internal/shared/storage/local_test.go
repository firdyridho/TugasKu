package storage

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestDetectPlatformLabel(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "Video YouTube"},
		{"https://youtu.be/abc123", "Video YouTube"},
		{"https://drive.google.com/file/d/123/view", "Google Drive"},
		{"https://www.loom.com/share/abc", "Video Loom"},
		{"https://docs.google.com/document/d/123/edit", "Google Docs"},
		{"https://www.canva.com/design/abc/view", "Proyek Canva"},
		{"https://www.figma.com/file/xyz/UI", "Desain Figma"},
		{"https://github.com/firdyridho/TugasKu", "Repositori GitHub"},
		{"https://spada.uns.ac.id/mod/assign", "Link spada.uns.ac.id"},
	}

	for _, tc := range cases {
		if got := DetectPlatformLabel(tc.url); got != tc.want {
			t.Fatalf("DetectPlatformLabel(%q) = %q, want %q", tc.url, got, tc.want)
		}
	}
}

func TestLocalStoreSaveAndSecurityChecks(t *testing.T) {
	dir := t.TempDir()
	store, err := NewLocalStore(dir, 1) // 1 MB limit for test
	if err != nil {
		t.Fatalf("NewLocalStore failed: %v", err)
	}
	userID := uuid.New()

	t.Run("accepts valid PDF and serves safely", func(t *testing.T) {
		body := &bytes.Buffer{}
		mw := multipart.NewWriter(body)
		fw, err := mw.CreateFormFile("file", "materi.pdf")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte("%PDF-1.4\n%sample pdf content\n"))
		_ = mw.Close()

		req := httptest.NewRequest("POST", "/api/v1/uploads", body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		file, hdr, err := req.FormFile("file")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		saved, err := store.SaveMultipartFile(userID, file, hdr)
		if err != nil {
			t.Fatalf("expected PDF to save, got err: %v", err)
		}
		if saved.MimeType != "application/pdf" {
			t.Fatalf("unexpected mime type %q", saved.MimeType)
		}
		abs, err := store.ResolveSafePath(saved.RelativePath)
		if err != nil || filepath.Dir(filepath.Dir(abs)) != dir {
			t.Fatalf("unexpected safe path %q (err=%v)", abs, err)
		}
	})

	t.Run("rejects disallowed extension", func(t *testing.T) {
		body := &bytes.Buffer{}
		mw := multipart.NewWriter(body)
		fw, _ := mw.CreateFormFile("file", "shell.php")
		_, _ = fw.Write([]byte("<?php echo 1; ?>"))
		_ = mw.Close()

		req := httptest.NewRequest("POST", "/api/v1/uploads", body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		file, hdr, err := req.FormFile("file")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		if _, err := store.SaveMultipartFile(userID, file, hdr); err != ErrExtensionNotAllowed {
			t.Fatalf("expected ErrExtensionNotAllowed, got %v", err)
		}
	})

	t.Run("rejects path traversal on ResolveSafePath", func(t *testing.T) {
		if _, err := store.ResolveSafePath("../outside.txt"); err != ErrFileNotFound {
			t.Fatalf("expected ErrFileNotFound on traversal, got %v", err)
		}
	})
}
