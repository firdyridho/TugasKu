package categories

import (
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

type CategoryDTO struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Slug       *string    `json:"slug"`
	ColorHex   string     `json:"color_hex"`
	IsDefault  bool       `json:"is_default"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreateCategoryRequest struct {
	Name     string `json:"name"`
	ColorHex string `json:"color_hex"`
}

type UpdateCategoryRequest struct {
	Name     string `json:"name"`
	ColorHex string `json:"color_hex"`
}

type ArchiveCategoryRequest struct {
	Archived bool `json:"archived"`
}

func ToCategoryDTO(c sqlc.Category) CategoryDTO {
	return CategoryDTO{
		ID:         c.ID,
		Name:       c.Name,
		Slug:       c.Slug,
		ColorHex:   c.ColorHex,
		IsDefault:  c.IsDefault,
		ArchivedAt: c.ArchivedAt,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
	}
}
