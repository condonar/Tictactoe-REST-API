package game

import (
	gameservice "tictactoe/internal/domain/service/game"

	"github.com/google/uuid"
)

func ToDatasourceFromDomain(game gameservice.Game) GameModel {
	return GameModel{
		ID:             game.ID,
		Cells:          ToInt32Cells(game.Board.Cells),
		Opponent:       game.Opponent,
		Status:         game.Status,
		UserID:         game.UserID,
		SecondPlayerID: uuidPtr(game.SecondPlayerID),
		TurnUserID:     uuidPtr(game.TurnUserID),
		WinnerID:       uuidPtr(game.WinnerID),
	}
}

func FromDatasourceToDomain(game GameModel) gameservice.Game {
	return gameservice.Game{
		ID:             game.ID,
		Opponent:       game.Opponent,
		Status:         game.Status,
		UserID:         game.UserID,
		SecondPlayerID: uuidValue(game.SecondPlayerID),
		TurnUserID:     uuidValue(game.TurnUserID),
		WinnerID:       uuidValue(game.WinnerID),
		Board: gameservice.Board{
			Cells: ToIntCells(game.Cells),
		},
	}
}

func ToInt32Cells(src [][]int) [][]int32 {
	if src == nil {
		return nil
	}
	dst := make([][]int32, len(src))
	for i := range src {
		dst[i] = make([]int32, len(src[i]))
		for j := range src[i] {
			dst[i][j] = int32(src[i][j])
		}
	}
	return dst
}

func ToIntCells(src [][]int32) [][]int {
	if src == nil {
		return nil
	}
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = make([]int, len(src[i]))
		for j := range src[i] {
			dst[i][j] = int(src[i][j])
		}
	}
	return dst
}

func uuidPtr(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func uuidValue(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

func FromDatasourceToDomains(gameModels []GameModel) []gameservice.Game {
	games := make([]gameservice.Game, 0, len(gameModels))
	for _, gameModel := range gameModels {
		games = append(games, FromDatasourceToDomain(gameModel))
	}
	return games
}
