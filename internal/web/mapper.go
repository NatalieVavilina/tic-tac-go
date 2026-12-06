package web

import (
	"tic-tac/internal/api"
	"tic-tac/internal/domain"
)

func ToDomainGame(model api.GameModel) domain.Game {
	var board domain.Board

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			board[row][col] = domain.Cell(model.Board[row][col])
		}
	}

	return domain.Game{
		UUID:  model.UUID,
		Board: board,
	}
}

func ToApiGame(game domain.Game) api.GameModel {
	var board api.BoardModel

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			board[row][col] = int(game.Board[row][col])
		}
	}

	return api.GameModel{
		UUID:          game.UUID,
		Board:         board,
		State:         string(game.State),
		Player1UUID:   game.Player1UUID,
		Player2UUID:   game.Player2UUID,
		Player1Symbol: int(game.Player1Symbol),
		Player2Symbol: int(game.Player2Symbol),
		CurrentTurn:   game.CurrentTurn,
		WinnerUUID:    game.WinnerUUID,
		VsComputer:    game.VsComputer,
	}
}
