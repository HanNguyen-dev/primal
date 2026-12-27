package main

import (
	"context"
	"errors"
	"fmt"
	common "go-database/pkg/common"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DATABASE_URL = "postgres://postgres:mypassword@localhost:5433/postgres"
)

func main() {
	common.Type()
	common.Pointer()
	common.MyErrors()
	run()
}

func run() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, DATABASE_URL)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	defer pool.Close()

	var name string
	var population int32
	err = pool.
		// QueryRow(context.Background(), "SELECT name, population FROM cities ORDER BY DESC LIMIT 1").
		QueryRow(context.Background(), "SELECT name, population FROM cities LIMIT 1").
		Scan(&name, &population)

	// var pgErr *pgconn.PgError

	if errors.Is(err, pgx.ErrNoRows) {
		fmt.Print("Hellop")
	}
	// if errors.Is(err, pgconn.PgError) {

	// }
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		return
	}

	fmt.Printf("First is %s with population %d\n", name, population)
}
