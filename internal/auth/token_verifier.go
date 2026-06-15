package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authv1 "todo-service/gen/go/auth/v1"
)

type grpcTokenVerifier struct {
	client authv1.AuthClient
}

func NewGRPCTokenVerifier(client authv1.AuthClient) *grpcTokenVerifier {
	return &grpcTokenVerifier{client: client}
}

func (v *grpcTokenVerifier) VerifyToken(ctx context.Context, tokenStr string) (uuid.UUID, error) {
	resp, err := v.client.ValidateToken(ctx, &authv1.ValidateTokenRequest{
		Token: tokenStr,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.Unauthenticated {
			return uuid.Nil, ErrInvalidToken
		}
		return uuid.Nil, fmt.Errorf("gRPC token validation failed: %w", err)
	}

	return uuid.Parse(resp.GetUserId())
}
