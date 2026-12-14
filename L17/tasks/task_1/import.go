package task1

import (
	"context"
	"errors"
	"io"
)

var ErrWorkers = errors.New("workers")
var ErrLine = errors.New("bad line")
var ErrNone = errors.New("no offer")

type Offer struct {
	Shop       string
	PriceCents int64
}

func Import(ctx context.Context, in io.Reader, out io.Writer, workers int, save func(context.Context, int64, string, int64) error) error {
	_, _, _, _, _ = ctx, in, out, workers, save
	return ErrWorkers
}

func Merge(a, b <-chan string) <-chan string {
	_, _ = a, b
	out := make(chan string)
	close(out)
	return out
}

func Fastest(ctx context.Context, a, b <-chan Offer) (Offer, error) {
	_, _, _ = ctx, a, b
	return Offer{}, nil
}
