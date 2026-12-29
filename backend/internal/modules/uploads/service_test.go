package uploads

import (
	"testing"

	"github.com/firdyridho/pleriva/backend/internal/shared/storage"
	"github.com/google/uuid"
)

func TestValidateCreateUploadInput(t *testing.T) {
	yt := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	courseID := uuid.New()
	orgID := uuid.New()

	t.Run("accepts URL-only upload with auto platform label", func(t *testing.T) {
		uploadType, title, linkURL, extraJSON, errs := ValidateCreateInput(CreateUploadInput{
			CourseID:   &courseID,
			Title:      "Video Kuliah Pertemuan 1",
			LinkURL:    &yt,
			ExtraLinks: []ExtraLinkDTO{{URL: "https://drive.google.com/file/d/abc/view"}},
		})
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got %+v", errs)
		}
		if uploadType != "material" || title != "Video Kuliah Pertemuan 1" || linkURL == nil {
			t.Fatalf("unexpected normalized fields")
		}
		if len(extraJSON) == 0 {
			t.Fatalf("expected encoded extra_links JSON")
		}
		if lbl := platformLabelPtr(linkURL); lbl == nil || *lbl != "Video YouTube" {
			t.Fatalf("expected Video YouTube label, got %v", lbl)
		}
	})

	t.Run("rejects mutual exclusion course_id and org_id", func(t *testing.T) {
		_, _, _, _, errs := ValidateCreateInput(CreateUploadInput{
			CourseID: &courseID,
			OrgID:    &orgID,
			Title:    "Materi ganda",
			LinkURL:  &yt,
		})
		if len(errs) == 0 {
			t.Fatalf("expected error when both course_id and org_id set")
		}
	})

	t.Run("rejects missing file and link_url", func(t *testing.T) {
		_, _, _, _, errs := ValidateCreateInput(CreateUploadInput{
			Title: "Kosong",
		})
		if len(errs) == 0 {
			t.Fatalf("expected error when neither file nor link_url provided")
		}
	})

	t.Run("falls back to original filename when title omitted for file upload", func(t *testing.T) {
		_, title, _, _, errs := ValidateCreateInput(CreateUploadInput{
			SavedFile: &storage.SavedFile{
				OriginalFilename: "slide-minggu-2.pdf",
				RelativePath:     "u/file.pdf",
				Size:             1234,
				MimeType:         "application/pdf",
			},
		})
		if len(errs) != 0 || title != "slide-minggu-2.pdf" {
			t.Fatalf("expected filename fallback, got title=%q errs=%+v", title, errs)
		}
	})
}
