package profile

import (
	"context"
	"time"

	"github.com/bmatei/libgo/awareauth"
)

type Profile struct {
	Sub       string
	CreatedAt time.Time
}

type Store interface {
	Create(ctx context.Context, sub string) error
	Get(ctx context.Context, sub string) (Profile, error)
	Delete(ctx context.Context, sub string) error
}

type ProfileService interface {
	awareauth.LoginHook
	awareauth.EraseHook

	Get(ctx context.Context, sub string) (Profile, error)
}

type service struct {
	store Store
}

var _ ProfileService = (*service)(nil)

func New(store Store) *service {
	return &service{store: store}
}

func (s *service) Get(ctx context.Context, sub string) (Profile, error) {
	if err := s.store.Create(ctx, sub); err != nil {
		return Profile{}, err
	}
	return s.store.Get(ctx, sub)
}

func (s *service) OnErase(ctx context.Context, sub string) error {
	return s.store.Delete(ctx, sub)
}

func (s *service) OnLogin(ctx context.Context, sub string) error {
	return s.store.Create(ctx, sub)
}
