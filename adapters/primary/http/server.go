package http

import (
	"1337b04rd/adapters/primary/http/handlers"
	"1337b04rd/adapters/primary/http/middleware"
	"1337b04rd/adapters/secondary/postgres"
	rickandmorty "1337b04rd/adapters/secondary/rickmorty"
	service "1337b04rd/domain/services"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
)

type Server struct {
	mux            *http.ServeMux
	port           int
	sessionService *service.SessionService
}

func NewServer(db *sql.DB, port int) *Server {
	server := &Server{
		mux:  http.NewServeMux(),
		port: port,
	}

	rickClient := rickandmorty.NewRickAndMortyClient()
	sessionRepo := postgres.NewPostgresSessionRepository(db)
	sessionService := service.NewSessionService(sessionRepo, rickClient)
	server.sessionService = sessionService

	server.setupRoutes(db)
	return server
}

func (s *Server) setupRoutes(db *sql.DB) {
	// Initialize dependencies
	postRepo := postgres.NewPostgresPostRepository(db)
	postService := service.NewPostgresPostService(postRepo)
	postHandler := handlers.NewPostHandler(postService)

	// Setup routes
	s.mux.HandleFunc("/post", postHandler.CreatePost)
	s.mux.HandleFunc("/health", s.healthHandler)
	s.mux.HandleFunc("/catalog", postHandler.Catalog)
	s.mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web"))))
}

func (s *Server) handler() http.Handler {
	return middleware.SessionMiddleware(s.sessionService)(s.mux)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) Start() error {
	slog.Info("Server is running on port", slog.Int("port", s.port))
	return http.ListenAndServe(":"+fmt.Sprint(s.port), s.handler())
}
