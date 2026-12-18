package game

import (
	"context"

	"github.com/google/uuid"
)

type GameService struct {
	gameRepository GameRepository
}

type GameRepository interface {
	CreateGame(ctx context.Context, game Game, userID uuid.UUID) error
	GetGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) (Game, error)
	PatchGame(ctx context.Context, game Game, userID uuid.UUID) error
	DeleteGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ListGame(ctx context.Context, userID uuid.UUID) ([]Game, error)
	GetGameByID(ctx context.Context, id uuid.UUID) (Game, error)
	JoinGame(ctx context.Context, game Game) error
}

func NewGameService(gameRepository GameRepository) *GameService {
	return &GameService{
		gameRepository: gameRepository,
	}
}
