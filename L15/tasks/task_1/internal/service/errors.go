package service

import (
	"errors"
	"fmt"

	"market/internal/storage/mongodb"
	"market/internal/storage/postgres"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ErrInUse             = errors.New("in use")
	ErrInvalid           = errors.New("invalid")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type Field string

const (
	FieldCategoryName       Field = "category name"
	FieldCategoryID         Field = "category id"
	FieldProductName        Field = "product name"
	FieldProductDescription Field = "product description"
	FieldPrice              Field = "price"
	FieldSort               Field = "sort"
	FieldPage               Field = "page"
	FieldPageSize           Field = "page size"
	FieldStockDelta         Field = "stock delta"
	FieldStockChangeType    Field = "stock change type"
	FieldStockLines         Field = "stock lines"
	FieldProductID          Field = "product id"
	FieldAuthor             Field = "author"
	FieldRating             Field = "rating"
	FieldComment            Field = "comment"
)

type InvalidError struct {
	Field Field
	Min   int
	Max   int
}

func (e *InvalidError) Error() string {
	if e.Min == 0 && e.Max == 0 {
		return "invalid " + string(e.Field)
	}

	return fmt.Sprintf("invalid %s: must be within %d..%d", e.Field, e.Min, e.Max)
}

func (e *InvalidError) Unwrap() error { return ErrInvalid }

func MapRepoError(err error) error {
	switch {
	case postgres.IsNotFound(err), mongodb.IsNotFound(err):
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	case postgres.IsUniqueViolation(err):
		return fmt.Errorf("%w: %w", ErrAlreadyExists, err)
	case postgres.IsForeignKeyViolation(err):
		return fmt.Errorf("%w: %w", ErrInUse, err)
	case postgres.IsNegativeStock(err):
		return fmt.Errorf("%w: %w", ErrInsufficientStock, err)
	default:
		return err
	}
}

func MapReferenceError(err error, field Field) error {
	if postgres.IsForeignKeyViolation(err) {
		return fmt.Errorf("%w: %w", &InvalidError{Field: field}, err)
	}

	return MapRepoError(err)
}
