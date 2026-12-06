package api

type BoardModel [3][3]int

type GameModel struct {
	UUID          string     `json:"uuid"`
	Board         BoardModel `json:"board"`
	State         string     `json:"state"`
	Player1UUID   string     `json:"player1_uuid"`
	Player2UUID   string     `json:"player2_uuid"`
	Player1Symbol int        `json:"player1_symbol"`
	Player2Symbol int        `json:"player2_symbol"`
	CurrentTurn   string     `json:"current_turn"`
	WinnerUUID    string     `json:"winner_uuid"`
	VsComputer    bool       `json:"vs_computer"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SignUpRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type SignUpResponse struct {
	Success bool `json:"success"`
}

type UserResponse struct {
	UUID  string `json:"uuid"`
	Login string `json:"login"`
}
