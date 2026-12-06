package datasource

import "tic-tac/internal/domain"

func ToDomainGame(model GameModel) domain.Game {
	var board domain.Board

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			board[row][col] = domain.Cell(model.Board[row][col])
		}
	}

	return domain.Game{
		UUID:          model.UUID,
		Board:         board,
		State:         domain.GameState(model.State),
		Player1UUID:   model.Player1UUID,
		Player2UUID:   model.Player2UUID,
		Player1Symbol: domain.Cell(model.Player1Symbol),
		Player2Symbol: domain.Cell(model.Player2Symbol),
		CurrentTurn:   model.CurrentTurn,
		WinnerUUID:    model.WinnerUUID,
		VsComputer:    model.VsComputer,
	}
}

func ToDatasourceGame(game domain.Game) GameModel {
	var board BoardModel

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			board[row][col] = int(game.Board[row][col])
		}
	}

	return GameModel{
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

func ToDomainUser(model UserModel) domain.User {
	return domain.User{
		UUID:     model.UUID,
		Login:    model.Login,
		Password: model.Password,
	}
}

func ToDatasourceUser(user domain.User) UserModel {
	return UserModel{
		UUID:     user.UUID,
		Login:    user.Login,
		Password: user.Password,
	}
}
