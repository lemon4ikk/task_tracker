package repo

import (
	"api/internal/templates"
	"context"
	"database/sql"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserRepository struct {
	conn *pgx.Conn
}

func NewUserRepository(conn *pgx.Conn) *UserRepository {
	return &UserRepository{
		conn: conn,
	}
}

func (ur *UserRepository) GetUserByCred(email string) (*templates.User, error) {
	var user templates.User
	err := ur.conn.QueryRow(context.Background(), "SELECT id, email, password_hash FROM users WHERE email = $1", email).Scan(&user.ID, &user.Email, &user.Password)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}

		return nil, err
	}

	return &user, nil
}

func (ur *UserRepository) GetUser(ctx context.Context, id int) (*templates.User, error) {
	var user templates.User
	err := ur.conn.QueryRow(ctx, "SELECT id, name, email FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}

		log.Fatalf("Query GetUser failed: %v\n", err)
		return nil, err
	}

	return &user, nil
}

func (ur *UserRepository) RegisterUser(name string, email string, hash []byte) (int, error) {
	var id int
	err := ur.conn.QueryRow(context.Background(), "INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id", name, email, hash).Scan(&id)
	if err != nil {
		log.Fatalf("Query RegisterUser failed: %v\n", err)
	}

	return id, nil
}
