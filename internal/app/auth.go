package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/platform"
	"strings"
	"time"
)

type AuthService struct {
	r        *Registry
	sessions map[string]account.Session
}

func NewAuthService(r *Registry) *AuthService {
	return &AuthService{r: r, sessions: map[string]account.Session{}}
}
func hash(v string) string { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:]) }
func (s *AuthService) Register(ctx context.Context, email, password string) (account.User, error) {
	email = account.NormalizeEmail(email)
	if email == "" || len(password) < 8 {
		return account.User{}, platform.E(platform.CodeInvalid, "email or password invalid", nil)
	}
	u := account.User{ID: uuid.NewString(), Email: email, PasswordHash: hash(password), CreatedAt: s.r.Clock.Now()}
	if err := s.r.Store.CreateUser(ctx, u); err != nil {
		return account.User{}, err
	}
	return u, nil
}
func (s *AuthService) Login(ctx context.Context, email, password string) (string, account.User, error) {
	u, err := s.r.Store.UserByEmail(ctx, account.NormalizeEmail(email))
	if err != nil {
		return "", account.User{}, platform.E(platform.CodeUnauthenticated, "credentials rejected", err)
	}
	if u.Disabled || u.PasswordHash != hash(password) {
		return "", account.User{}, platform.E(platform.CodeUnauthenticated, "credentials rejected", nil)
	}
	token := uuid.NewString()
	s.sessions[token] = account.Session{ID: uuid.NewString(), UserID: u.ID, TokenHash: hash(token), ExpiresAt: s.r.Clock.Now().Add(24 * time.Hour), CreatedAt: s.r.Clock.Now()}
	return token, u, nil
}
func (s *AuthService) Logout(_ context.Context, token string) error {
	if x, ok := s.sessions[token]; ok {
		now := s.r.Clock.Now()
		x.Revoke(now)
		s.sessions[token] = x
	}
	return nil
}
func (s *AuthService) Authenticate(_ context.Context, token string) (account.Session, error) {
	token = strings.TrimSpace(token)
	x, ok := s.sessions[token]
	if !ok || !x.Active(s.r.Clock.Now()) {
		return account.Session{}, errors.New("session expired")
	}
	return x, nil
}
