package datasource

import (
	"context"
	"encoding/json"

	"tic-tac/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(game domain.Game) error {
	model := ToDatasourceGame(game)

	boardJSON, err := json.Marshal(model.Board)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(
		context.Background(),
		`INSERT INTO games (
            uuid, board, state,
            player1_uuid, player2_uuid,
            player1_symbol, player2_symbol,
            current_turn, winner_uuid, vs_computer
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        ON CONFLICT (uuid) DO UPDATE SET
            board = EXCLUDED.board,
            state = EXCLUDED.state,
            player1_uuid = EXCLUDED.player1_uuid,
            player2_uuid = EXCLUDED.player2_uuid,
            player1_symbol = EXCLUDED.player1_symbol,
            player2_symbol = EXCLUDED.player2_symbol,
            current_turn = EXCLUDED.current_turn,
            winner_uuid = EXCLUDED.winner_uuid,
            vs_computer = EXCLUDED.vs_computer`,
		model.UUID,
		boardJSON,
		model.State,
		model.Player1UUID,
		model.Player2UUID,
		model.Player1Symbol,
		model.Player2Symbol,
		model.CurrentTurn,
		model.WinnerUUID,
		model.VsComputer,
	)

	return err
}

func (r *Repository) SaveMove(game domain.Game, previousBoard domain.Board, playerUUID string) (bool, error) {
	before, err := json.Marshal(previousBoard)
	if err != nil {
		return false, err
	}

	after, err := json.Marshal(game.Board)
	if err != nil {
		return false, err
	}

	result, err := r.db.Exec(
		context.Background(),
		`UPDATE games
		SET board = $1::jsonb, state = $2, current_turn = $3, winner_uuid = $4
		WHERE uuid = $5
		  AND board = $6::jsonb
		  AND current_turn = $7
		  AND state = $8`,
		after,
		string(game.State),
		game.CurrentTurn,
		game.WinnerUUID,
		game.UUID,
		before,
		playerUUID,
		string(domain.InProgress),
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}

func (r *Repository) Get(uuid string) (domain.Game, error) {
	var model GameModel
	var boardJSON []byte

	err := r.db.QueryRow(
		context.Background(),
		`SELECT
            uuid, board, state,
            player1_uuid, player2_uuid,
            player1_symbol, player2_symbol,
            current_turn, winner_uuid, vs_computer
        FROM games
        WHERE uuid = $1`,
		uuid,
	).Scan(
		&model.UUID,
		&boardJSON,
		&model.State,
		&model.Player1UUID,
		&model.Player2UUID,
		&model.Player1Symbol,
		&model.Player2Symbol,
		&model.CurrentTurn,
		&model.WinnerUUID,
		&model.VsComputer,
	)

	if err != nil {
		return domain.Game{}, err
	}

	err = json.Unmarshal(boardJSON, &model.Board)
	if err != nil {
		return domain.Game{}, err
	}

	return ToDomainGame(model), nil
}

func (r *Repository) GetAvailableGames() ([]domain.Game, error) {
	rows, err := r.db.Query(
		context.Background(),
		`SELECT
            uuid, board, state,
            player1_uuid, player2_uuid,
            player1_symbol, player2_symbol,
            current_turn, winner_uuid, vs_computer
        FROM games
        WHERE state = $1
          AND vs_computer = FALSE
          AND player1_uuid <> ''
          AND player2_uuid = ''`,
		string(domain.WaitingForPlayers),
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	games := make([]domain.Game, 0)

	for rows.Next() {
		var model GameModel
		var boardJSON []byte

		err := rows.Scan(
			&model.UUID,
			&boardJSON,
			&model.State,
			&model.Player1UUID,
			&model.Player2UUID,
			&model.Player1Symbol,
			&model.Player2Symbol,
			&model.CurrentTurn,
			&model.WinnerUUID,
			&model.VsComputer,
		)

		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(boardJSON, &model.Board)
		if err != nil {
			return nil, err
		}

		games = append(games, ToDomainGame(model))
	}

	return games, rows.Err()
}

func (r *Repository) JoinGame(gameUUID, playerUUID string) (bool, error) {
	result, err := r.db.Exec(
		context.Background(),
		`UPDATE games
		SET player2_uuid = $2, state = $3
		WHERE uuid = $1
		  AND state = $4
		  AND vs_computer = FALSE
		  AND player1_uuid <> ''
		  AND player1_uuid <> $2
		  AND player2_uuid = ''
		  AND $2 <> ''`,
		gameUUID,
		playerUUID,
		string(domain.InProgress),
		string(domain.WaitingForPlayers),
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}
