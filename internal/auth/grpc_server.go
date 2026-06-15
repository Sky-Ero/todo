package auth

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authv1 "todo-service/gen/go/auth/v1"
	"todo-service/internal/platform/ctxerr"
)

type grpcServer struct {
	authv1.UnimplementedAuthServer
	authService *service
}

func RegisterGRPCServer(s *grpc.Server, authService *service) {
	authv1.RegisterAuthServer(s, &grpcServer{authService: authService})
}

func (s *grpcServer) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	token := req.GetToken()

	userID, err := s.authService.VerifyToken(ctx, token)
	if err != nil {
		ctxerr.SetErr(ctx, err)
		switch {
		case errors.Is(err, ErrInvalidToken):
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		case errors.Is(err, ErrTokenExpired):
			return nil, status.Error(codes.Unauthenticated, "token expired")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &authv1.ValidateTokenResponse{UserId: userID.String()}, nil
}
