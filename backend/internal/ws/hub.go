package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	clientSendBufferSize = 64
	readLimitBytes       = 4096
	writeTimeout         = 3 * time.Second
)

// Client : Represent a single connected browser WebSocket session.
type Client struct {
	conn *websocket.Conn
	send chan []byte
}

// Hub : Manage active WebSocket clients and broadcast messages to all listeners.
type Hub struct {
	clients        map[*Client]struct{}
	register       chan *Client
	unregister     chan *Client
	broadcast      chan []byte
	done           chan struct{}
	originPatterns []string
	clientCount    atomic.Int64
}

// NewHub : Create a new reusable WebSocket Hub with allowed origin patterns.
func NewHub(originPatterns []string) *Hub {
	return &Hub{
		clients:        make(map[*Client]struct{}),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		broadcast:      make(chan []byte, 128),
		done:           make(chan struct{}),
		originPatterns: originPatterns,
	}
}

// Run : Process register, unregister, and broadcast events until context is canceled.
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = struct{}{}
			h.clientCount.Add(1)

		case client := <-h.unregister:
			if _, exists := h.clients[client]; exists {
				delete(h.clients, client)
				close(client.send)
				h.clientCount.Add(-1)
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Disconnect slow clients whose buffer is full so others stay smooth
					delete(h.clients, client)
					close(client.send)
					h.clientCount.Add(-1)
					_ = client.conn.CloseNow()
				}
			}

		case <-ctx.Done():
			close(h.done)
			for client := range h.clients {
				delete(h.clients, client)
				close(client.send)
				_ = client.conn.CloseNow()
			}
			h.clientCount.Store(0)
			return
		}
	}
}

// Broadcast : Marshal payload to JSON once and enqueue it for all connected clients.
func (h *Hub) Broadcast(payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("ws broadcast marshal failed: %v", err)
		return
	}

	select {
	case h.broadcast <- data:
	case <-h.done:
	default:
		log.Println("ws broadcast channel full, dropping message")
	}
}

// ClientCount : Return the current number of active WebSocket viewers.
func (h *Hub) ClientCount() int {
	return int(h.clientCount.Load())
}

// ServeWS : Upgrade an HTTP request to WebSocket and manage its read/write lifecycle.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, getInitialState func() any) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: h.originPatterns,
	})
	if err != nil {
		log.Printf("ws accept failed: %v", err)
		return
	}
	conn.SetReadLimit(readLimitBytes)

	client := &Client{
		conn: conn,
		send: make(chan []byte, clientSendBufferSize),
	}

	// Queue initial state snapshot before registering so the client syncs immediately
	if getInitialState != nil {
		if initialData, err := json.Marshal(getInitialState()); err == nil {
			client.send <- initialData
		}
	}

	select {
	case h.register <- client:
	case <-h.done:
		_ = conn.CloseNow()
		return
	}

	defer func() {
		select {
		case h.unregister <- client:
		case <-h.done:
		}
		_ = conn.CloseNow()
	}()

	go h.writeLoop(r.Context(), client)
	h.readLoop(r.Context(), client)
}

// writeLoop : Deliver queued outbound messages to a single client connection.
func (h *Hub) writeLoop(ctx context.Context, client *Client) {
	for {
		select {
		case msg, ok := <-client.send:
			if !ok {
				return
			}
			writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := client.conn.Write(writeCtx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				// Close socket to unblock readLoop and trigger client cleanup
				_ = client.conn.CloseNow()
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// readLoop : Drain incoming frames to process WebSocket pings and detect disconnects.
func (h *Hub) readLoop(ctx context.Context, client *Client) {
	for {
		if _, _, err := client.conn.Read(ctx); err != nil {
			return
		}
	}
}
