package api

import (
	"context"
	"net/http"
	"time"

	"kicklive/internal/chat"
	"kicklive/internal/config"
	"kicklive/internal/match"
	"kicklive/internal/stream"
	"kicklive/web"
)

type Server struct {
	http *http.Server
}

func NewServer(cfg *config.Config) (*Server, error) {
	store, err := match.NewStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}

	hub := chat.NewHub()
	go hub.Run()

	proxy := stream.NewProxy(func(id string) (string, bool) {
		m, ok := store.Get(id)
		if !ok || m.StreamURL == "" {
			return "", false
		}
		return m.StreamURL, true
	})

	mux := http.NewServeMux()

	mh := &matchHandler{store: store, secret: cfg.Secret}
	ch := &chatHandler{hub: hub, store: store}

	mux.HandleFunc("GET /api/matches", mh.list)
	mux.HandleFunc("GET /api/matches/{id}", mh.get)
	mux.HandleFunc("POST /api/matches", mh.create)
	mux.HandleFunc("PATCH /api/matches/{id}", mh.update)
	mux.HandleFunc("DELETE /api/matches/{id}", mh.delete)

	mux.HandleFunc("GET /ws/{matchID}", ch.connect)

	mux.Handle("/stream/{matchID}", proxy)
	mux.Handle("/stream/{matchID}/{seg...}", proxy)

	mux.Handle("/", http.FileServer(http.FS(web.Static)))

	return &Server{
		http: &http.Server{
			Addr:        ":" + cfg.Port,
			Handler:     corsMiddleware(mux),
			IdleTimeout: 60 * time.Second,
		},
	}, nil
}

func (s *Server) Run() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.http.Shutdown(ctx)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Admin-Secret")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
