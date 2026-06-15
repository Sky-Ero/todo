package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"todo-service/internal/platform/jwt"

	"github.com/google/uuid"
)

type Hasher interface {
	Hash(password string) ([]byte, error)
	Compare(hash []byte, password string) error
}

type TokenSigner interface {
	SignAccess(userID uuid.UUID) (string, error)
}

type TokenVerifier interface {
	VerifyToken(ctx context.Context, tokenStr string) (uuid.UUID, error)
}

type CredentialRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type TokenRepository interface {
	Save(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error
	GetOwner(ctx context.Context, token string) (uuid.UUID, time.Time, error)
	Delete(ctx context.Context, token string) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}

type service struct {
	userRepo      CredentialRepository
	tokenRepo     TokenRepository
	hasher        Hasher
	tokenSigner   TokenSigner
	tokenVerifier TokenVerifier
}

func NewService(userRepo CredentialRepository, tokenRepo TokenRepository, hasher Hasher, signer TokenSigner, verifier TokenVerifier) *service {
	return &service{userRepo: userRepo, tokenRepo: tokenRepo, hasher: hasher, tokenSigner: signer, tokenVerifier: verifier}
}

type RegisterParams struct {
	Name     string
	Email    string
	Password string
}

func (s *service) RegisterUser(ctx context.Context, params RegisterParams) (*User, error) {
	passwordHash, err := s.hasher.Hash(params.Password)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user, err := NewUser(params.Name, params.Email, string(passwordHash))
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}
	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	return user, nil
}

type AuthenticateParams struct {
	Email    string
	Password string
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func (s *service) Authenticate(ctx context.Context, email, password string) (TokenPair, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return TokenPair{}, ErrInvalidCredentials
		}
		return TokenPair{}, fmt.Errorf("getting user by email: %w", err)
	}

	refreshToken, err := generateRandomString(32)
	if err != nil {
		return TokenPair{}, err
	}

	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := s.tokenRepo.Save(ctx, user.ID, refreshToken, expiresAt); err != nil {
		return TokenPair{}, err
	}

	accessToken, err := s.tokenSigner.SignAccess(user.ID)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) Refresh(ctx context.Context, oldToken string) (TokenPair, error) {
	userID, expiresAt, err := s.tokenRepo.GetOwner(ctx, oldToken)
	if err != nil {
		return TokenPair{}, fmt.Errorf("getting refresh token owner: %w", err)
	}

	if time.Now().After(expiresAt) {
		_ = s.tokenRepo.Delete(ctx, oldToken)
		return TokenPair{}, ErrSessionExpired
	}

	if err := s.tokenRepo.Delete(ctx, oldToken); err != nil {
		return TokenPair{}, fmt.Errorf("deleting old refresh token: %w", err)
	}

	newToken, err := generateRandomString(32)
	if err != nil {
		return TokenPair{}, fmt.Errorf("generating new refresh token: %w", err)
	}

	newExpiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := s.tokenRepo.Save(ctx, userID, newToken, newExpiresAt); err != nil {
		return TokenPair{}, fmt.Errorf("saving new refresh token: %w", err)
	}

	accessToken, err := s.tokenSigner.SignAccess(userID)
	if err != nil {
		return TokenPair{}, fmt.Errorf("signing new access token: %w", err)
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newToken,
	}, nil
}

func (s *service) Logout(ctx context.Context, userID uuid.UUID) error {
	// TODO: add session management to allow invalidating specific sessions instead of all
	return s.tokenRepo.DeleteByUserID(ctx, userID)
}

func (s *service) VerifyToken(ctx context.Context, jwtToken string) (uuid.UUID, error) {
	userID, err := s.tokenVerifier.VerifyToken(ctx, jwtToken)
	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return uuid.Nil, ErrTokenExpired
		case errors.Is(err, jwt.ErrInvalidToken):
			return uuid.Nil, ErrInvalidToken
		default:
			return uuid.Nil, err
		}
	}
	return userID, nil
}

func generateRandomString(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
