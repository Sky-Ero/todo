package grpcx

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"
)

func Serve(ctx context.Context, log *slog.Logger, srv *grpc.Server, lis net.Listener) error {
	serverErr := make(chan error, 1)
	go func() {
		log.Info("starting gRPC server", slog.String("addr", lis.Addr().String()))
		if err := srv.Serve(lis); err != nil {
			serverErr <- fmt.Errorf("grpc serve: %w", err)
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("gRPC shutdown signal received")
	}

	srv.GracefulStop()
	log.Info("gRPC server gracefully stopped")
	return nil
}
