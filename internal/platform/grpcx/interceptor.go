package grpcx

import (
	"context"
	"log/slog"
	"time"
	"todo-service/internal/platform/logger"

	"google.golang.org/grpc"
)

// logging interceptor
func ServerLoggingInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		ctx = withErrSlot(logger.WithLogger(ctx, log))

		reply, err := handler(ctx, req)
		duration := time.Since(start)

		if err != nil {
			internalErr := reqErr(ctx)
			if internalErr != nil {
				err = internalErr
			}
			log.Error("RPC failed:", slog.String("method", info.FullMethod), slog.Duration("duration", duration), slog.Any("error", err))
		} else {
			log.Info("RPC succeeded:", slog.String("method", info.FullMethod), slog.Duration("duration", duration))
		}
		return reply, err
	}
}

func ServerOptionWithLogger(logger *slog.Logger) grpc.ServerOption {
	return grpc.ChainUnaryInterceptor(ServerLoggingInterceptor(logger))
}

func ClientLoggingInterceptor(logger *slog.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		err := invoker(ctx, method, req, reply, cc, opts...)
		duration := time.Since(start)

		if err != nil {
			internalErr := reqErr(ctx)
			if internalErr != nil {
				err = internalErr
			}
			logger.Error("RPC failed:", slog.String("method", method), slog.Duration("duration", duration), slog.Any("error", err))
		} else {
			logger.Info("RPC succeeded:", slog.String("method", method), slog.Duration("duration", duration))
		}
		return err
	}
}
