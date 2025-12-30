package main

import (
	"log"
	"net/http"

	"users-api/internal/db"
	"users-api/internal/server"
	"users-api/internal/user"
)

func main() {
	dbConn := db.NewSQLiteInMemory()

	// cria tabela (normalmente via migration)
	dbConn.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL
		)
	`)

	userRepo := user.NewRepository(dbConn)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	mux := server.NewHTTPServer(userHandler)

	log.Println("Servidor rodando em :8080")
	http.ListenAndServe(":8080", mux)
}