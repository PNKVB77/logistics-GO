package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func explainByPlate(ctx context.Context, pool *pgxpool.Pool, plate string) (string, error) {
	rows, err := pool.Query(ctx,
		"EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM vehicles WHERE plate_number = $1", plate)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return "", err
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return strings.Join(lines, "\n"), nil
}

func main() {
	ctx := context.Background()

	dsn := os.Getenv("TEST_EXPLAIN_URL")
	if dsn == "" {
		log.Fatal("TEST_EXPLAIN_URL не задана")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	plan, err := explainByPlate(ctx, pool, "P123456")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(plan)
}
