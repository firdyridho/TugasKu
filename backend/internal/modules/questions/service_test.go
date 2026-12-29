package questions

import (
	"testing"

	"github.com/google/uuid"
)

func TestValidateCreateQuestionInput(t *testing.T) {
	qText := "Hitung kompleksitas waktu Merge Sort."
	courseID := uuid.New()
	orgID := uuid.New()

	t.Run("accepts valid question with default medium difficulty", func(t *testing.T) {
		title, diff, parsedQText, _, _, _, _, _, errs := ValidateCreateInput(CreateQuestionInput{
			CourseID:     &courseID,
			Title:        "Latihan Asimtotik #1",
			QuestionText: &qText,
		})
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got %+v", errs)
		}
		if title != "Latihan Asimtotik #1" || diff != "medium" || parsedQText == nil {
			t.Fatalf("unexpected result: title=%q diff=%q", title, diff)
		}
	})

	t.Run("rejects both course_id and org_id", func(t *testing.T) {
		_, _, _, _, _, _, _, _, errs := ValidateCreateInput(CreateQuestionInput{
			CourseID:     &courseID,
			OrgID:        &orgID,
			Title:        "Soal ganda",
			QuestionText: &qText,
		})
		if len(errs) == 0 {
			t.Fatalf("expected error when both course_id and org_id provided")
		}
	})

	t.Run("rejects empty question content and invalid difficulty", func(t *testing.T) {
		_, _, _, _, _, _, _, _, errs := ValidateCreateInput(CreateQuestionInput{
			Title:      "Tanpa isi",
			Difficulty: "extreme",
		})
		if len(errs) < 2 {
			t.Fatalf("expected 2 validation errors, got %+v", errs)
		}
	})
}
