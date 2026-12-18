package game

type Board struct {
	Cells [][]int `json:"cells"`
}

type GameRequest struct {
	Board Board `json:"board"`
}

type GameDTOResponse struct {
	ID         string `json:"id"`
	Board      Board  `json:"board"`
	Result     string `json:"result"`
	Status     string `json:"status"`
	TurnUserID string `json:"turn_user_id"`
	WinnerID   string `json:"winner_id"`
}

type CreateGameRequest struct {
	Opponent string `json:"opponent" validate:"required,min=6,max=8"`
}

func NewCreateGameRequest(opponent string) CreateGameRequest {
	return CreateGameRequest{
		Opponent: opponent,
	}
}
