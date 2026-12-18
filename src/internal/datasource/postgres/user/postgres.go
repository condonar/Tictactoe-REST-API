package user

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool      *pgxpool.Pool
	opTimeout time.Duration
}

func NewUserRepository(pool *pgxpool.Pool, opTimeout time.Duration) *UserRepository {
	return &UserRepository{pool: pool, opTimeout: opTimeout}
}

func (p *UserRepository) OpTimeout() time.Duration {
	return p.opTimeout
}
