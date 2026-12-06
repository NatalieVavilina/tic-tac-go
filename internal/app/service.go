package app

import (
	"errors"

	"github.com/google/uuid"

	"tic-tac/internal/domain"
)

var ErrGameNotJoinable = errors.New("game is not available to join")
var ErrNotGameParticipant = errors.New("user is not a participant in this game")
var ErrGameNotInProgress = errors.New("game is not in progress")
var ErrNotPlayerTurn = errors.New("it is not this player's turn")
var ErrGameChanged = errors.New("game changed while the move was being processed")
var ErrWrongPlayerSymbol = errors.New("move must use the player's symbol")

type GameRepository interface {
	Save(game domain.Game) error
	Get(uuid string) (domain.Game, error)
	GetAvailableGames() ([]domain.Game, error)
	JoinGame(gameUUID, playerUUID string) (bool, error)
	SaveMove(game domain.Game, previousBoard domain.Board, playerUUID string) (bool, error)
}

type Service struct {
	repository GameRepository
}

func NewService(repository GameRepository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreateGame(playerUUID string, vsComputer bool) (domain.Game, error) {
	game := domain.Game{
		UUID:          uuid.NewString(),
		Board:         domain.Board{},
		State:         domain.WaitingForPlayers,
		Player1UUID:   playerUUID,
		Player1Symbol: domain.X,
		Player2Symbol: domain.O,
		CurrentTurn:   playerUUID,
		VsComputer:    vsComputer,
	}

	if vsComputer {
		game.State = domain.InProgress
	}

	err := s.repository.Save(game)
	if err != nil {
		return domain.Game{}, err
	}

	return game, nil
}

func (s *Service) GetAvailableGames() ([]domain.Game, error) {
	return s.repository.GetAvailableGames()
}

func (s *Service) GetGame(gameUUID string) (domain.Game, error) {
	return s.repository.Get(gameUUID)
}

func (s *Service) JoinGame(gameUUID, playerUUID string) error {
	joined, err := s.repository.JoinGame(gameUUID, playerUUID)
	if err != nil {
		return err
	}
	if !joined {
		return ErrGameNotJoinable
	}
	return nil
}

func (s *Service) getGameForTurn(gameUUID, playerUUID string) (domain.Game, error) {
	game, err := s.repository.Get(gameUUID)
	if err != nil {
		return domain.Game{}, err
	}

	if playerUUID == "" || (playerUUID != game.Player1UUID && playerUUID != game.Player2UUID) {
		return domain.Game{}, ErrNotGameParticipant
	}
	if game.State != domain.InProgress {
		return domain.Game{}, ErrGameNotInProgress
	}

	if game.CurrentTurn != playerUUID {
		return domain.Game{}, ErrNotPlayerTurn
	}

	return game, nil
}

func (s *Service) applyPlayerMove(game domain.Game, playerUUID string, board domain.Board) (domain.Game, error) {
	updatedGame := game
	updatedGame.Board = board
	if err := s.ValidateBoard(game, updatedGame); err != nil {
		return domain.Game{}, err
	}

	symbol := game.Player1Symbol
	if playerUUID == game.Player2UUID {
		symbol = game.Player2Symbol
	}

	for row := range game.Board {
		for col, oldCell := range game.Board[row] {
			newCell := board[row][col]
			if oldCell != newCell && newCell != symbol {
				return domain.Game{}, ErrWrongPlayerSymbol
			}
		}
	}

	return updatedGame, nil
}

func (s *Service) MakeMove(gameUUID, playerUUID string, board domain.Board) (domain.Game, error) {
	previous, err := s.getGameForTurn(gameUUID, playerUUID)
	if err != nil {
		return domain.Game{}, err
	}

	game, err := s.applyPlayerMove(previous, playerUUID, board)
	if err != nil {
		return domain.Game{}, err
	}

	if game.VsComputer {
		game, err = s.finishComputerTurn(game, playerUUID)
	} else {
		game, err = s.finishMultiplayerTurn(game, playerUUID)
	}
	if err != nil {
		return domain.Game{}, err
	}

	saved, err := s.repository.SaveMove(game, previous.Board, playerUUID)
	if err != nil {
		return domain.Game{}, err
	}
	if !saved {
		return domain.Game{}, ErrGameChanged
	}

	return game, nil
}

func (s *Service) finishMultiplayerTurn(game domain.Game, playerUUID string) (domain.Game, error) {
	playerSymbol := game.Player1Symbol
	nextPlayerUUID := game.Player2UUID
	if playerUUID == game.Player2UUID {
		playerSymbol = game.Player2Symbol
		nextPlayerUUID = game.Player1UUID
	}

	switch {
	case hasWinner(game.Board, playerSymbol):
		game.State = domain.Win
		game.WinnerUUID = playerUUID
		game.CurrentTurn = ""
	case isBoardFull(game.Board):
		game.State = domain.Draw
		game.CurrentTurn = ""
	default:
		game.CurrentTurn = nextPlayerUUID
	}

	return game, nil
}

func (s *Service) finishComputerTurn(game domain.Game, playerUUID string) (domain.Game, error) {
	if !s.CheckGameOver(game) {
		updatedGame, err := s.makeComputerMove(game)
		if err != nil {
			return domain.Game{}, err
		}
		game = updatedGame
	}

	switch {
	case hasWinner(game.Board, game.Player1Symbol):
		game.State = domain.Win
		game.WinnerUUID = playerUUID
	case hasWinner(game.Board, game.Player2Symbol):
		game.State = domain.Win
		game.WinnerUUID = ""
	case isBoardFull(game.Board):
		game.State = domain.Draw
	}

	if game.State != domain.InProgress {
		game.CurrentTurn = ""
	}

	return game, nil
}

func (s *Service) GetNextMove(game domain.Game) (domain.Game, error) {
	previousGame, err := s.repository.Get(game.UUID)
	if err != nil {
		previousGame = domain.Game{
			UUID: game.UUID,
			Board: domain.Board{
				{domain.Empty, domain.Empty, domain.Empty},
				{domain.Empty, domain.Empty, domain.Empty},
				{domain.Empty, domain.Empty, domain.Empty},
			},
		}
	}

	err = s.ValidateBoard(previousGame, game)
	if err != nil {
		return domain.Game{}, err
	}

	if s.CheckGameOver(game) {
		err = s.repository.Save(game)
		if err != nil {
			return domain.Game{}, err
		}

		return game, nil
	}

	updatedGame, err := s.makeComputerMove(game)
	if err != nil {
		return domain.Game{}, err
	}

	err = s.repository.Save(updatedGame)
	if err != nil {
		return domain.Game{}, err
	}

	return updatedGame, nil
}

func (s *Service) ValidateBoard(previous domain.Game, current domain.Game) error {
	if previous.UUID != current.UUID {
		return errors.New("game UUID was changed")
	}

	changedCells := 0

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			oldCell := previous.Board[row][col]
			newCell := current.Board[row][col]

			if oldCell != domain.Empty && oldCell != newCell {
				return errors.New("previous moves were changed")
			}

			if oldCell == domain.Empty && newCell != domain.Empty {
				changedCells++
			}
		}
	}

	if changedCells != 1 {
		return errors.New("player must change exactly one cell")
	}

	return nil
}

func (s *Service) CheckGameOver(game domain.Game) bool {
	board := game.Board

	for i := 0; i < 3; i++ {
		if board[i][0] != domain.Empty && board[i][0] == board[i][1] && board[i][1] == board[i][2] {
			return true
		}

		if board[0][i] != domain.Empty && board[0][i] == board[1][i] && board[1][i] == board[2][i] {
			return true
		}
	}

	if board[0][0] != domain.Empty && board[0][0] == board[1][1] && board[1][1] == board[2][2] {
		return true
	}

	if board[0][2] != domain.Empty && board[0][2] == board[1][1] && board[1][1] == board[2][0] {
		return true
	}

	return isBoardFull(board)
}

func (s *Service) makeComputerMove(game domain.Game) (domain.Game, error) {
	bestScore := -1000
	bestRow := -1
	bestCol := -1

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			if game.Board[row][col] == domain.Empty {
				game.Board[row][col] = domain.Computer

				score := s.minimax(game.Board, false)

				game.Board[row][col] = domain.Empty

				if score > bestScore {
					bestScore = score
					bestRow = row
					bestCol = col
				}
			}
		}
	}

	if bestRow == -1 || bestCol == -1 {
		return game, errors.New("no empty cells")
	}

	game.Board[bestRow][bestCol] = domain.Computer

	return game, nil
}

func (s *Service) minimax(board domain.Board, isComputerTurn bool) int {
	if hasWinner(board, domain.Computer) {
		return 10
	}

	if hasWinner(board, domain.Player) {
		return -10
	}

	if isBoardFull(board) {
		return 0
	}

	if isComputerTurn {
		bestScore := -1000

		for row := 0; row < 3; row++ {
			for col := 0; col < 3; col++ {
				if board[row][col] == domain.Empty {
					board[row][col] = domain.Computer

					score := s.minimax(board, false)

					board[row][col] = domain.Empty

					if score > bestScore {
						bestScore = score
					}
				}
			}
		}

		return bestScore
	}

	bestScore := 1000

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			if board[row][col] == domain.Empty {
				board[row][col] = domain.Player

				score := s.minimax(board, true)

				board[row][col] = domain.Empty

				if score < bestScore {
					bestScore = score
				}
			}
		}
	}

	return bestScore
}

func hasWinner(board domain.Board, cell domain.Cell) bool {
	for i := 0; i < 3; i++ {
		if board[i][0] == cell && board[i][1] == cell && board[i][2] == cell {
			return true
		}

		if board[0][i] == cell && board[1][i] == cell && board[2][i] == cell {
			return true
		}
	}

	if board[0][0] == cell && board[1][1] == cell && board[2][2] == cell {
		return true
	}

	if board[0][2] == cell && board[1][1] == cell && board[2][0] == cell {
		return true
	}

	return false
}

func isBoardFull(board domain.Board) bool {
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			if board[row][col] == domain.Empty {
				return false
			}
		}
	}

	return true
}
