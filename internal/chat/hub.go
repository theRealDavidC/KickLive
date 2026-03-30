package chat

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = pongWait * 9 / 10
	maxMsgSize = 512
)

type Message struct {
	Username string    `json:"username"`
	Content  string    `json:"content"`
	At       time.Time `json:"at"`
}

type client struct {
	hub     *Hub
	conn    *websocket.Conn
	send    chan []byte
	matchID string
	name    string
}

type broadcast struct {
	matchID string
	payload []byte
}

type Hub struct {
	mu         sync.Mutex
	rooms      map[string]map[*client]struct{}
	register   chan *client
	unregister chan *client
	broadcast  chan broadcast
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*client]struct{}),
		register:   make(chan *client, 16),
		unregister: make(chan *client, 16),
		broadcast:  make(chan broadcast, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			if h.rooms[c.matchID] == nil {
				h.rooms[c.matchID] = make(map[*client]struct{})
			}
			h.rooms[c.matchID][c] = struct{}{}
			h.mu.Unlock()

		case c := <-h.unregister:
			h.mu.Lock()
			if room := h.rooms[c.matchID]; room != nil {
				if _, ok := room[c]; ok {
					delete(room, c)
					close(c.send)
				}
			}
			h.mu.Unlock()

		case b := <-h.broadcast:
			h.mu.Lock()
			for c := range h.rooms[b.matchID] {
				select {
				case c.send <- b.payload:
				default:
					delete(h.rooms[b.matchID], c)
					close(c.send)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) Serve(conn *websocket.Conn, matchID, username string) {
	c := &client{
		hub:     h,
		conn:    conn,
		send:    make(chan []byte, 64),
		matchID: matchID,
		name:    username,
	}
	h.register <- c
	go c.writePump()
	c.readPump()
}

func (c *client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMsgSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		msg := Message{Username: c.name, Content: string(raw), At: time.Now()}
		b, _ := json.Marshal(msg)
		c.hub.broadcast <- broadcast{matchID: c.matchID, payload: b}
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case data, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
