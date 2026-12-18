package game

import (
	gameservice "tictactoe/internal/domain/service/game"

	"github.com/google/uuid"
)

func ToWebFromDomain(game gameservice.Game) GameDTOResponse {
	return GameDTOResponse{
		ID: game.ID.String(),
		Board: Board{
			Cells: copyCells(game.Board.Cells),
		},
		Result:     game.Result,
		Status:     game.Status,
		TurnUserID: uuidString(game.TurnUserID),
		WinnerID:   uuidString(game.WinnerID),
	}
}

func uuidString(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

func FromWebToDomain(game GameRequest) gameservice.Game {
	return gameservice.Game{
		Board: gameservice.Board{
			Cells: copyCells(game.Board.Cells),
		},
	}
}

func ToWebFromDomains(games []gameservice.Game) []GameDTOResponse {
	gamesResponse := make([]GameDTOResponse, len(games))

	for i, game := range games {
		gamesResponse[i] = ToWebFromDomain(game)
	}

	return gamesResponse
}

func copyCells(src [][]int) [][]int {
	if src == nil {
		return nil
	}
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = make([]int, len(src[i]))
		copy(dst[i], src[i])
	}
	return dst
}
