package domain

type GameState string

const (
	WaitingForPlayers GameState = "waiting_for_players"
	InProgress        GameState = "in_progress"
	Draw              GameState = "draw"
	Win               GameState = "win"
)

type Game struct {
	UUID          string
	Board         Board
	State         GameState
	Player1UUID   string
	Player2UUID   string
	Player1Symbol Cell
	Player2Symbol Cell
	CurrentTurn   string
	WinnerUUID    string
	VsComputer    bool
}
