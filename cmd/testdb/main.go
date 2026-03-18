package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"voice-erp/internal/db"
)

func main() {
	_ = os.Setenv("DATABASE_URL", "postgres://voice_erp:voice_erp_dev_password@localhost:5432/voice_erp?sslmode=disable")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}
	defer pool.Close()

	var now time.Time
	err = pool.QueryRow(ctx, "select now()").Scan(&now)
	if err != nil {
		log.Fatalf("query error: %v", err)
	}

	fmt.Println("DB OK")
	fmt.Println("Server time:", now)
}
