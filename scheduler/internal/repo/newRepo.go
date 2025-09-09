package repo

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

const (
	connStr = "postgres://postgres:111@postgres:5432/task-traker"
)

func InitDb() *pgx.Conn {
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		log.Fatalf("Unable to connect: %v\n", err)
	}

	return conn
}
