package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Profile is a read-only view of a user's credentials, without the secret bits.
type Profile struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	IsAdmin   bool      `json:"is_admin"`
	CreatedAt time.Time `json:"created_at"`
}

type profileRepo interface {
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
}

type ProfileService struct {
	repo profileRepo
}

func NewProfileService(repo profileRepo) *ProfileService {
	return &ProfileService{repo: repo}
}

func (s *ProfileService) Get(ctx context.Context, userID uuid.UUID) (Profile, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return Profile{}, err
	}

	return Profile{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		IsAdmin:   user.IsAdmin,
		CreatedAt: user.CreatedAt,
	}, nil
}
