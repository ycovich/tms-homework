package task1

import (
	"context"
	"io"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Demo(ctx context.Context, target string, w io.Writer) error {
	_, _, _ = ctx, target, w
	return status.Error(codes.Unimplemented, "demo")
}
