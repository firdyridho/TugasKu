package storage

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
)

var (
	ErrExtensionNotAllowed = errors.New("ekstensi berkas tidak diizinkan")
	ErrFileTooLarge        = errors.New("ukuran berkas melebihi batas maksimal 25 MB")
	ErrInvalidMIME         = errors.New("tipe MIME berkas tidak sesuai atau tidak diizinkan")
	ErrFileNotFound        = errors.New("berkas tidak ditemukan di penyimpanan")
)

// AllowedExtensions lists the exact 16 permitted upload extensions per PRD Section 7.6.
var AllowedExtensions = map[string]string{
	".pdf":  "application/pdf",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".mp4":  "video/mp4",
	".mov":  "video/quicktime",
	".zip":  "application/zip",
	".txt":  "text/plain; charset=utf-8",
}

type SavedFile struct {
	OriginalFilename string
	RelativePath     string
	Size             int64
	MimeType         string
}

type LocalStore struct {
	baseDir  string
	maxBytes int64
}

func NewLocalStore(baseDir string, maxSizeMB int64) (*LocalStore, error) {
	if maxSizeMB <= 0 {
		maxSizeMB = 25
	}
	abs, err := filepath.Abs(strings.TrimSpace(baseDir))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalStore{
		baseDir:  abs,
		maxBytes: maxSizeMB * 1024 * 1024,
	}, nil
}

func (s *LocalStore) MaxBytes() int64 {
	return s.maxBytes
}

func isAllowedDetectedMIME(ext, detected string) bool {
	base := strings.ToLower(strings.TrimSpace(strings.Split(detected, ";")[0]))
	switch ext {
	case ".pdf":
		return base == "application/pdf"
	case ".jpg", ".jpeg":
		return base == "image/jpeg"
	case ".png":
		return base == "image/png"
	case ".gif":
		return base == "image/gif"
	case ".webp":
		return base == "image/webp"
	case ".zip", ".docx", ".pptx", ".xlsx":
		return base == "application/zip" || base == "application/octet-stream"
	case ".doc", ".ppt", ".xls":
		return base == "application/octet-stream" || base == "application/msword" ||
			base == "application/vnd.ms-powerpoint" || base == "application/vnd.ms-excel"
	case ".mp4", ".mov":
		return base == "video/mp4" || base == "video/quicktime" || base == "application/octet-stream"
	case ".txt":
		return strings.HasPrefix(base, "text/")
	default:
		return false
	}
}

func (s *LocalStore) SaveMultipartFile(userID uuid.UUID, file multipart.File, header *multipart.FileHeader) (*SavedFile, error) {
	origName := filepath.Base(strings.TrimSpace(header.Filename))
	ext := strings.ToLower(filepath.Ext(origName))
	canonicalMIME, ok := AllowedExtensions[ext]
	if !ok {
		return nil, ErrExtensionNotAllowed
	}

	if header.Size > s.maxBytes {
		return nil, ErrFileTooLarge
	}

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	head = head[:n]
	detected := http.DetectContentType(head)
	if !isAllowedDetectedMIME(ext, detected) {
		return nil, ErrInvalidMIME
	}

	fileID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	userDir := filepath.Join(s.baseDir, userID.String())
	if err := os.MkdirAll(userDir, 0o750); err != nil {
		return nil, err
	}

	relPath := filepath.ToSlash(filepath.Join(userID.String(), fileID.String()+ext))
	absPath := filepath.Join(s.baseDir, filepath.FromSlash(relPath))

	dst, err := os.OpenFile(absPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		_ = dst.Close()
		if cleanup {
			_ = os.Remove(absPath)
		}
	}()

	if _, err := dst.Write(head); err != nil {
		return nil, err
	}

	limited := io.LimitReader(file, s.maxBytes-int64(len(head))+1)
	copied, err := io.Copy(dst, limited)
	if err != nil {
		return nil, err
	}
	totalSize := int64(len(head)) + copied
	if totalSize > s.maxBytes {
		return nil, ErrFileTooLarge
	}

	cleanup = false
	return &SavedFile{
		OriginalFilename: origName,
		RelativePath:     relPath,
		Size:             totalSize,
		MimeType:         canonicalMIME,
	}, nil
}

func (s *LocalStore) ResolveSafePath(relPath string) (string, error) {
	cleaned := filepath.Clean(filepath.FromSlash(relPath))
	if cleaned == "." || strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		return "", ErrFileNotFound
	}
	abs := filepath.Join(s.baseDir, cleaned)
	if !strings.HasPrefix(abs, s.baseDir+string(filepath.Separator)) {
		return "", ErrFileNotFound
	}
	return abs, nil
}

func (s *LocalStore) Remove(relPath string) error {
	if strings.TrimSpace(relPath) == "" {
		return nil
	}
	abs, err := s.ResolveSafePath(relPath)
	if err != nil {
		return err
	}
	err = os.Remove(abs)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *LocalStore) ServeFile(w http.ResponseWriter, r *http.Request, relPath, origName, mimeType, disposition string) error {
	abs, err := s.ResolveSafePath(relPath)
	if err != nil {
		return ErrFileNotFound
	}
	if _, err := os.Stat(abs); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrFileNotFound
		}
		return err
	}

	dispType := "inline"
	if strings.EqualFold(strings.TrimSpace(disposition), "attachment") {
		dispType = "attachment"
	}

	filename := filepath.Base(strings.TrimSpace(origName))
	if filename == "" || filename == "." {
		filename = filepath.Base(abs)
	}

	if strings.TrimSpace(mimeType) == "" {
		ext := strings.ToLower(filepath.Ext(filename))
		if known, ok := AllowedExtensions[ext]; ok {
			mimeType = known
		} else {
			mimeType = "application/octet-stream"
		}
	}

	// Force attachment for non-previewable active content formats to harden XSS/active file handling.
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pdf", ".jpg", ".jpeg", ".png", ".gif", ".webp", ".mp4", ".mov", ".txt":
	default:
		dispType = "attachment"
	}

	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", mime.FormatMediaType(dispType, map[string]string{"filename": filename}))
	http.ServeFile(w, r, abs)
	return nil
}

// DetectPlatformLabel classifies a link URL into friendly Indonesian platform labels per PRD 7.6.
func DetectPlatformLabel(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "Tautan"
	}

	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	pathLower := strings.ToLower(u.Path)

	switch {
	case host == "youtu.be" || strings.Contains(host, "youtube.com"):
		return "Video YouTube"
	case strings.Contains(host, "drive.google.com"):
		return "Google Drive"
	case strings.Contains(host, "loom.com"):
		return "Video Loom"
	case strings.Contains(host, "docs.google.com"):
		if strings.Contains(pathLower, "/presentation") {
			return "Google Slides"
		}
		if strings.Contains(pathLower, "/spreadsheets") {
			return "Google Sheets"
		}
		return "Google Docs"
	case strings.Contains(host, "canva.com"):
		return "Proyek Canva"
	case strings.Contains(host, "figma.com"):
		return "Desain Figma"
	case strings.Contains(host, "github.com"):
		return "Repositori GitHub"
	default:
		return "Link " + host
	}
}
