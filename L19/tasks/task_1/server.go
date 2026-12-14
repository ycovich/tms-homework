package task1

import (
	"context"
	"io"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	currencyv1 "task1/gen/currency/v1"
)

type Server struct {
	currencyv1.UnimplementedCurrencyServiceServer
}

func (s *Server) Convert(context.Context, *currencyv1.ConvertRequest) (*currencyv1.ConvertResponse, error) {
	return nil, status.Error(codes.Unimplemented, "convert")
}

func LogUnary(log io.Writer) grpc.UnaryServerInterceptor {
	return func(context.Context, any, *grpc.UnaryServerInfo, grpc.UnaryHandler) (any, error) {
		_, _ = log, log
		return nil, status.Error(codes.Unimplemented, "log")
	}
}

func Serve(ctx context.Context, lis net.Listener, log io.Writer) error {
	_, _, _ = ctx, lis, log
	return status.Error(codes.Unimplemented, "serve")
}
