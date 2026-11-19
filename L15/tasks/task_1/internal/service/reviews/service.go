package reviews

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"market/internal/model"
	"market/internal/service"

	"github.com/google/uuid"
)

const (
	MinAuthorLength  = 1
	MaxAuthorLength  = 100
	MinRating        = 1
	MaxRating        = 5
	MinCommentLength = 1
	MaxCommentLength = 2000
)

type repo interface {
	Create(ctx context.Context, review *model.Review) error
	ByProduct(ctx context.Context, productID int64, page model.Page) ([]model.Review, int, error)
	Delete(ctx context.Context, reviewID uuid.UUID) error
}

type productFinder interface {
	ByID(ctx context.Context, productID int64) (*model.Product, error)
}

type Service struct {
	repo     repo
	products productFinder
}

func New(repo repo, products productFinder) *Service {
	return &Service{repo: repo, products: products}
}

func normalize(review *model.Review) error {
	review.Author = strings.Join(strings.Fields(review.Author), " ")
	review.Comment = strings.TrimSpace(review.Comment)

	if length := utf8.RuneCountInString(review.Author); length < MinAuthorLength || length > MaxAuthorLength {
		return fmt.Errorf("review author %q: %w", review.Author,
			&service.InvalidError{Field: service.FieldAuthor, Min: MinAuthorLength, Max: MaxAuthorLength})
	}

	if review.Rating < MinRating || review.Rating > MaxRating {
		return fmt.Errorf("review rating %d: %w", review.Rating,
			&service.InvalidError{Field: service.FieldRating, Min: MinRating, Max: MaxRating})
	}

	if length := utf8.RuneCountInString(review.Comment); length < MinCommentLength || length > MaxCommentLength {
		return fmt.Errorf("review comment: %w",
			&service.InvalidError{Field: service.FieldComment, Min: MinCommentLength, Max: MaxCommentLength})
	}

	return nil
}
