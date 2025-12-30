package server

import (
	"net/http"

	"users-api/internal/user"
)

func NewHTTPServer(userHandler *user.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/users", userHandler.Create)

	return mux
}