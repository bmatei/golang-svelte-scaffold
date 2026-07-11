package profile

import (
	"context"

	"github.com/bmatei/libgo/db"
)

type pgStore struct {
	db db.Connection
}

var _ Store = (*pgStore)(nil)

func NewStore(conn db.Connection) *pgStore {
	return &pgStore{db: conn}
}

func (s *pgStore) Create(ctx context.Context, sub string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO profiles (sub) VALUES ($1) ON CONFLICT (sub) DO NOTHING`, sub)
	return err
}

func (s *pgStore) Get(ctx context.Context, sub string) (Profile, error) {
	var p Profile

	err := s.db.QueryRow(ctx, `SELECT sub, created_at FROM profiles WHERE sub = $1`, sub).
		Scan(&p.Sub, &p.CreatedAt)
	if err != nil {
		return Profile{}, err
	}

	return p, nil
}

func (s *pgStore) Delete(ctx context.Context, sub string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM profiles WHERE sub = $1`, sub)
	return err
}
