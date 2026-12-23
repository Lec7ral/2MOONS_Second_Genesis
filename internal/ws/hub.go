package ws

import (
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client representa una conexión WebSocket de un usuario.
type Client struct {
	Conn   *websocket.Conn
	UserID int64

	// sendMu serializa las escrituras: gorilla/websocket solo permite un
	// escritor concurrente por conexión.
	sendMu sync.Mutex
}

// Send envía un mensaje de texto al cliente de forma segura entre goroutines.
// Un deadline evita que un cliente lento bloquee el ticker y el Hub.
func (c *Client) Send(message []byte) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if err := c.Conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	defer c.Conn.SetWriteDeadline(time.Time{})
	return c.Conn.WriteMessage(websocket.TextMessage, message)
}

// Close cierra la conexión esperando a que no haya una escritura en curso.
func (c *Client) Close() error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	return c.Conn.Close()
}

// Hub mantiene el conjunto de clientes conectados.
type Hub struct {
	clients     map[*Client]bool
	Registers   chan *Client
	Unregisters chan *Client
	Mu          sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		Registers:   make(chan *Client),
		Unregisters: make(chan *Client),
	}
}

func (h *Hub) Register(client *Client) {
	h.Registers <- client
}

func (h *Hub) Unregister(client *Client) {
	h.Unregisters <- client
}

// Snapshot devuelve una copia de los clientes conectados en este momento.
func (h *Hub) Snapshot() []*Client {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	return clients
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Registers:
			h.Mu.Lock()
			h.clients[client] = true
			log.Printf("Cliente registrado para el usuario ID: %d", client.UserID)
			h.Mu.Unlock()
		case client := <-h.Unregisters:
			h.Mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
				log.Printf("Cliente desregistrado para el usuario ID: %d", client.UserID)
			}
			h.Mu.Unlock()
		}
	}
}
