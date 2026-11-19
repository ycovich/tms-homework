package categories

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"market/internal/model"
	"market/internal/service"
)

const (
	MinNameLength = 1
	MaxNameLength = 100
)

type repo interface {
	Create(ctx context.Context, category *model.Category) error
	ByID(ctx context.Context, categoryID int64) (*model.Category, error)
	List(ctx context.Context) ([]model.Category, error)
	Rename(ctx context.Context, category *model.Category) error
	Delete(ctx context.Context, categoryID int64) error
}

type Service struct {
	repo repo
}

func New(repo repo) *Service {
	return &Service{repo: repo}
}

func normalize(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if length := utf8.RuneCountInString(name); length < MinNameLength || length > MaxNameLength {
		return "", fmt.Errorf("category name %q: %w", name,
			&service.InvalidError{Field: service.FieldCategoryName, Min: MinNameLength, Max: MaxNameLength})
	}

	return name, nil
}
