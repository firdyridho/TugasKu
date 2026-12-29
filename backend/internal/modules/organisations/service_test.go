package organisations

import "testing"

func TestValidateCreateOrganisation(t *testing.T) {
	t.Run("accepts minimal Hard Required name with default community type", func(t *testing.T) {
		orgType, errs := ValidateCreateOrganisation(CreateOrganisationRequest{
			Name: "Himpunan Mahasiswa Informatika",
		})
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got %+v", errs)
		}
		if orgType != "community" {
			t.Fatalf("expected default community, got %s", orgType)
		}
	})

	t.Run("rejects empty name and invalid org_type", func(t *testing.T) {
		_, errs := ValidateCreateOrganisation(CreateOrganisationRequest{
			Name:    "   ",
			OrgType: "club",
		})
		if len(errs) < 2 {
			t.Fatalf("expected 2 errors, got %+v", errs)
		}
	})
}
