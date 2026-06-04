package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

var dburl = "postgres://postgres:example@db:5432"

func main() {
	conn, err := pgx.Connect(context.Background(), dburl)
	if err != nil {
		log.Fatalf("connect error: %s", err)
	}

	defer conn.Close(context.Background())

	var greeting string
	err = conn.QueryRow(context.Background(), "select 'Hello, world!'").Scan(&greeting)

	if err != nil {
		log.Fatalf("query error: %s", err)
	}

	log.Println("success!")

	conn.Close(context.Background())
}
