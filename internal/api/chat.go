package api

import (
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
	"kicklive/internal/chat"
	"kicklive/internal/match"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(*http.Request) bool { return true },
}

type chatHandler struct {
	hub   *chat.Hub
	store *match.Store
}

func (h *chatHandler) connect(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("matchID")
	if _, ok := h.store.Get(matchID); !ok {
		http.Error(w, "match not found", http.StatusNotFound)
		return
	}

	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if username == "" {
		username = "Guest"
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	h.hub.Serve(conn, matchID, username)
}
