package core_server

import (
	"net/http"

	core_router "github.com/MaximShekshaev/kinotowerGOO/internal/core/router"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
)

type Server struct {
	http.Server
}

func NewServer(db *repository.DB) *Server {
	router := core_router.NewRouter(db)

	return &Server{
		Server: http.Server{
			Addr:    ":8080",
			Handler: router.RegisterRoutes(),
		},
	}
}
