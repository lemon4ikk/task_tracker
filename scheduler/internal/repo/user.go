package repo

import (
	"context"
	"scheduler/internal/templates"

	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	conn *pgx.Conn
}

func NewUserRepository(conn *pgx.Conn) *UserRepository {
	return &UserRepository{
		conn: conn,
	}
}

func (ur *UserRepository) GetAllUsers(ctx context.Context) ([]*templates.User, error) {
	var users []*templates.User

	rows, err := ur.conn.Query(context.Background(), "SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user templates.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			return nil, err
		}

		users = append(users, &user)
	}

	return users, nil
}
