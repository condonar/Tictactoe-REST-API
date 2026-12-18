package game

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type GameRepository struct {
	pool      *pgxpool.Pool
	opTimeout time.Duration
}

func NewGameRepository(pool *pgxpool.Pool, opTimeout time.Duration) *GameRepository {
	return &GameRepository{pool: pool, opTimeout: opTimeout}
}

func (p *GameRepository) OpTimeout() time.Duration {
	return p.opTimeout
}
