package datasource

import (
	"context"

	"tic-tac/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(user domain.User) error {
	model := ToDatasourceUser(user)

	_, err := r.db.Exec(
		context.Background(),
		`INSERT INTO users (uuid, login, password)
         VALUES ($1, $2, $3)`,
		model.UUID,
		model.Login,
		model.Password,
	)

	return err
}

func (r *UserRepository) GetByLogin(login string) (domain.User, error) {
	var model UserModel

	err := r.db.QueryRow(
		context.Background(),
		`SELECT uuid, login, password
         FROM users
         WHERE login = $1`,
		login,
	).Scan(
		&model.UUID,
		&model.Login,
		&model.Password,
	)

	if err != nil {
		return domain.User{}, err
	}

	return ToDomainUser(model), nil
}

func (r *UserRepository) GetByUUID(uuid string) (domain.User, error) {
	var model UserModel

	err := r.db.QueryRow(
		context.Background(),
		`SELECT uuid, login, password
         FROM users
         WHERE uuid = $1`,
		uuid,
	).Scan(
		&model.UUID,
		&model.Login,
		&model.Password,
	)

	if err != nil {
		return domain.User{}, err
	}

	return ToDomainUser(model), nil
}
