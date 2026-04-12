package main

import (
	"app/src/infrastructure/database"
	"app/src/infrastructure/router"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/meeting_rooms?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := database.NewDB(dbURL)
	if err != nil {
		log.Fatalf("データベース接続に失敗しました: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("マイグレーションに失敗しました: %v", err)
	}

	r := router.NewRouter(db)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("サーバーを起動します: %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("サーバーの起動に失敗しました: %v", err)
	}
}
