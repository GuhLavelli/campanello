package auth

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Service struct {
	repo   *Repository
	secret []byte
	ttl    time.Duration
}

func NewService(repo *Repository, secret []byte, ttl time.Duration) *Service {
	return &Service{repo: repo, secret: secret, ttl: ttl}
}

func (s *Service) Login(ctx context.Context, email, plain string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))

	u, err := s.repo.GetByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}
	if err := Verify(u.PasswordHash, plain); err != nil {
		return "", ErrInvalidCredentials
	}
	return GenerateToken(s.secret, u.ID, u.Email, s.ttl)
}

func (s *Service) ChangePassword(ctx context.Context, userID int64, current, next string) error {
	if !validPasswordLen(next) {
		return ErrWeakPassword
	}
	if current == next {
		return ErrSamePassword
	}

	u, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := Verify(u.PasswordHash, current); err != nil {
		return ErrInvalidCredentials
	}

	hash, err := Hash(next)
	if err != nil {
		return err
	}
	return s.repo.UpdatePasswordHash(ctx, userID, hash)
}

func validPasswordLen(p string) bool {
	n := len(p)
	return n >= MinPasswordLen && n <= MaxPasswordLen
}
