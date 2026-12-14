package task1

import (
	"context"
	"errors"
	"strings"
	"unicode"
)

var ErrBlank = errors.New("blank name")
var ErrInvalid = errors.New("invalid id")

type Product struct {
	ID         int64
	Name       string
	PriceCents int64
}

type Store interface {
	Get(ctx context.Context, id int64) (Product, error)
}

type Memory interface {
	Get(id int64) (Product, bool)
	Set(id int64, p Product)
}

type Cache interface {
	Memory
	Delete(id int64)
}

type PriceStore interface {
	SetPrice(ctx context.Context, id int64, priceCents int64) error
}

func CleanName(name string) (string, error) {
	name = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, name)
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "", ErrBlank
	}
	return strings.Join(parts, " "), nil
}

func Card(ctx context.Context, id int64, store Store, mem Memory) (Product, error) {
	if id <= 0 {
		return Product{}, ErrInvalid
	}
	if p, ok := mem.Get(id); ok {
		return p, nil
	}
	p, err := store.Get(ctx, id)
	if err != nil {
		return Product{}, err
	}
	mem.Set(id, p)
	return p, nil
}

func ApplyPrice(ctx context.Context, id int64, priceCents int64, prices PriceStore, mem Cache) error {
	if err := prices.SetPrice(ctx, id, priceCents); err != nil {
		return err
	}
	mem.Delete(id)
	return nil
}
