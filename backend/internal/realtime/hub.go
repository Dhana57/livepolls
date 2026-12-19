package realtime

import (
	"context"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

// ChannelPrefix is the Redis Pub/Sub channel namespace: pollupdates:<pollId>.
const ChannelPrefix = "pollupdates:"

type client struct {
	conn *websocket.Conn
	send chan []byte
	done chan struct{}
}

// Hub subscribes to Redis Pub/Sub and fans messages out to local WebSocket clients.
// Because every server instance subscribes, the app scales horizontally.
type Hub struct {
	rdb      *redis.Client
	mu       sync.RWMutex
	rooms    map[string]map[*client]struct{}
	upgrader websocket.Upgrader
}

func NewHub(rdb *redis.Client, allowedOrigins []string) *Hub {
	return &Hub{
		rdb:   rdb,
		rooms: make(map[string]map[*client]struct{}),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" {
					return true
				}
				for _, o := range allowedOrigins {
					if o == "*" || o == origin {
						return true
					}
				}
				return false
			},
		},
	}
}

// Run blocks, relaying Redis messages to WebSocket rooms until ctx is cancelled.
func (h *Hub) Run(ctx context.Context) {
	sub := h.rdb.PSubscribe(ctx, ChannelPrefix+"*")
	defer sub.Close()
	ch := sub.Channel() // auto-reconnects
	for {
		select {
		case <-ctx.Done():
			return
		case m, ok := <-ch:
			if !ok {
				return
			}
			h.broadcast(strings.TrimPrefix(m.Channel, ChannelPrefix), []byte(m.Payload))
		}
	}
}

func (h *Hub) broadcast(pollID string, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.rooms[pollID] {
		select {
		case c.send <- payload:
		default:
			c.conn.Close() // too slow: drop it, it will reconnect and get a fresh snapshot
		}
	}
}

func (h *Hub) add(pollID string, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[pollID] == nil {
		h.rooms[pollID] = make(map[*client]struct{})
	}
	h.rooms[pollID][c] = struct{}{}
}

func (h *Hub) remove(pollID string, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms[pollID], c)
	if len(h.rooms[pollID]) == 0 {
		delete(h.rooms, pollID)
	}
}

// Serve upgrades the request and streams updates for one poll. It blocks until the client leaves.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, pollID string, snapshot []byte) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}
	c := &client{conn: conn, send: make(chan []byte, 16), done: make(chan struct{})}
	h.add(pollID, c)
	if snapshot != nil {
		c.send <- snapshot
	}
	go h.writePump(c)
	h.readPump(pollID, c)
}

func (h *Hub) readPump(pollID string, c *client) {
	defer func() {
		h.remove(pollID, c)
		close(c.done)
		c.conn.Close()
	}()
	c.conn.SetReadLimit(512)
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) writePump(c *client) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case msg := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				c.conn.Close()
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.conn.Close()
				return
			}
		case <-c.done:
			return
		}
	}
}
