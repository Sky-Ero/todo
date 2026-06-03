package auth

import "golang.org/x/crypto/bcrypt"

type bcryptHasher struct{ cost int }

func NewBcryptHasher(cost int) *bcryptHasher { return &bcryptHasher{cost: cost} }

func (h *bcryptHasher) Hash(pw string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(pw), h.cost)
}
func (h *bcryptHasher) Compare(hash []byte, pw string) error {
	return bcrypt.CompareHashAndPassword(hash, []byte(pw))
}
