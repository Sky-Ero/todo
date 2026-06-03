package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
)

type Hasher interface {
	Hash(password string) ([]byte, error)
	Compare(hash []byte, password string) error
}

type TokenSigner interface {
	SignAccess(userID int64) (string, error)
}

type CredRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByEmail(ctx context.Context, email string) (*User, error)
}

type TokenRepository interface {
	SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error
	GetRefreshTokenOwner(ctx context.Context, token string) (int64, time.Time, error)
	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteRefreshTokensByUserID(ctx context.Context, userID int64) error
}

type service struct {
	userRepo  CredRepository
	tokenRepo TokenRepository
	hasher    Hasher
	signer    TokenSigner
}

func NewService(userRepo CredRepository, tokenRepo TokenRepository, hasher Hasher, signer TokenSigner) *service {
	return &service{userRepo: userRepo, tokenRepo: tokenRepo, hasher: hasher, signer: signer}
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
	err = s.userRepo.CreateUser(ctx, user)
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

func (s *service) AuthenticateUser(ctx context.Context, email, password string) (TokenPair, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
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
	if err := s.tokenRepo.SaveRefreshToken(ctx, user.ID, refreshToken, expiresAt); err != nil {
		return TokenPair{}, err
	}

	accessToken, err := s.signer.SignAccess(user.ID)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) Refresh(ctx context.Context, oldToken string) (TokenPair, error) {
	userID, expiresAt, err := s.tokenRepo.GetRefreshTokenOwner(ctx, oldToken)
	if err != nil {
		return TokenPair{}, fmt.Errorf("getting refresh token owner: %w", err)
	}

	if time.Now().After(expiresAt) {
		_ = s.tokenRepo.DeleteRefreshToken(ctx, oldToken)
		return TokenPair{}, ErrSessionExpired
	}

	if err := s.tokenRepo.DeleteRefreshToken(ctx, oldToken); err != nil {
		return TokenPair{}, fmt.Errorf("deleting old refresh token: %w", err)
	}

	newToken, err := generateRandomString(32)
	if err != nil {
		return TokenPair{}, fmt.Errorf("generating new refresh token: %w", err)
	}

	newExpiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := s.tokenRepo.SaveRefreshToken(ctx, userID, newToken, newExpiresAt); err != nil {
		return TokenPair{}, fmt.Errorf("saving new refresh token: %w", err)
	}

	// 4. Генерируем новый Access Token
	accessToken, err := s.signer.SignAccess(userID)
	if err != nil {
		return TokenPair{}, fmt.Errorf("signing new access token: %w", err)
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newToken,
	}, nil
}

func (s *service) Logout(ctx context.Context, userID int64) error {
	// TODO: add session management to allow invalidating specific sessions instead of all
	return s.tokenRepo.DeleteRefreshTokensByUserID(ctx, userID)
}

func generateRandomString(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
