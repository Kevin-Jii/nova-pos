package main

import (
	"context"
	"fmt"
	"os"

	"api-server/internal/migration"
)

func main() {
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	ctx := context.Background()
	db, err := migration.Open(ctx, os.Getenv("NOVA_POS_DATABASE_DSN"))
	if err == nil {
		defer db.Close()
		err = migration.Run(ctx, db, command)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
