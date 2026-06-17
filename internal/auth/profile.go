package auth

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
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
	rdb  *redis.Client
	ttl  time.Duration
}

func NewProfileService(repo profileRepo, rdb *redis.Client, ttl time.Duration) *ProfileService {
	return &ProfileService{repo: repo, rdb: rdb, ttl: ttl}
}

func profileCacheKey(userID uuid.UUID) string {
	return "profile:" + userID.String()
}

func (s *ProfileService) Get(ctx context.Context, userID uuid.UUID) (Profile, error) {
	key := profileCacheKey(userID)

	if data, err := s.rdb.Get(ctx, key).Bytes(); err == nil {
		var p Profile
		if json.Unmarshal(data, &p) == nil {
			return p, nil
		}
	}

	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return Profile{}, err
	}

	p := Profile{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		IsAdmin:   user.IsAdmin,
		CreatedAt: user.CreatedAt,
	}

	if data, err := json.Marshal(p); err == nil {
		s.rdb.Set(ctx, key, data, s.ttl)
	}

	return p, nil
}
