package categories

import (
	"testing"
)

func TestValidateCategoryInput(t *testing.T) {
	tests := []struct {
		name      string
		catName   string
		colorHex  string
		wantCount int
	}{
		{
			name:      "valid category",
			catName:   "Praktikum",
			colorHex:  "#5B2633",
			wantCount: 0,
		},
		{
			name:      "empty name rejected",
			catName:   "   ",
			colorHex:  "#5B2633",
			wantCount: 1,
		},
		{
			name:      "invalid color hex rejected",
			catName:   "Spiritual",
			colorHex:  "94576D",
			wantCount: 1,
		},
		{
			name:      "both name and color invalid",
			catName:   "",
			colorHex:  "red",
			wantCount: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateCategoryInput(tc.catName, tc.colorHex)
			if len(errs) != tc.wantCount {
				t.Fatalf("expected %d validation errors, got %d (%+v)", tc.wantCount, len(errs), errs)
			}
		})
	}
}

func TestStarterCategoriesSpec(t *testing.T) {
	expected := map[string]string{
		"Kuliah":     "#7773A3",
		"Organisasi": "#51847C",
		"Personal":   "#738C78",
		"Self-Dev":   "#A9824C",
	}

	if len(StarterCategories) != len(expected) {
		t.Fatalf("expected %d starter categories, got %d", len(expected), len(StarterCategories))
	}

	for _, c := range StarterCategories {
		wantColor, ok := expected[c.Name]
		if !ok {
			t.Fatalf("unexpected starter category %q", c.Name)
		}
		if c.ColorHex != wantColor {
			t.Fatalf("category %q expected color %s, got %s", c.Name, wantColor, c.ColorHex)
		}
	}
}
