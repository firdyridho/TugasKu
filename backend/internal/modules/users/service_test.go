package users

import (
	"context"
	"testing"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

type mockQuerier struct {
	sqlc.Querier
}

func TestUpdateProfileValidation(t *testing.T) {
	svc := NewService(&mockQuerier{})
	_, err := svc.UpdateProfile(context.Background(), uuid.New(), UpdateProfileRequest{
		FullName: "   ",
	})
	if err == nil {
		t.Fatal("expected validation error for blank full_name")
	}
}

func TestChangePasswordValidation(t *testing.T) {
	svc := NewService(&mockQuerier{})
	err := svc.ChangePassword(context.Background(), uuid.New(), ChangePasswordRequest{
		OldPassword:     "oldpass123",
		NewPassword:     "short",
		ConfirmPassword: "short",
	})
	if err == nil {
		t.Fatal("expected validation error for short new_password")
	}

	errMismatch := svc.ChangePassword(context.Background(), uuid.New(), ChangePasswordRequest{
		OldPassword:     "oldpass123",
		NewPassword:     "ValidPassword123",
		ConfirmPassword: "DifferentPassword123",
	})
	if errMismatch == nil {
		t.Fatal("expected validation error for confirm_password mismatch")
	}
}

func TestUpdatePreferencesValidation(t *testing.T) {
	svc := NewService(&mockQuerier{})
	_, err := svc.UpdatePreferences(context.Background(), uuid.New(), UpdatePreferencesRequest{
		Timezone:  "Invalid/Zone",
		Theme:     "neon",
		WeekStart: "friday",
	})
	if err == nil {
		t.Fatal("expected validation error for invalid preferences")
	}
}
