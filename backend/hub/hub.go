package hub

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// ServerMessage define a estrutura de mensagens enviadas DO servidor PARA o cliente
type ServerMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// Hub mantém o conjunto de clientes ativos e transmite mensagens para eles.
type Hub struct {
	// Clientes registrados.
	clients map[*websocket.Conn]bool

	// Mensagens de entrada dos clientes.
	broadcast chan []byte

	// Registrar solicitações do cliente.
	register chan *websocket.Conn

	// Desregistrar solicitações do cliente.
	unregister chan *websocket.Conn

	// Mutex para proteger o map de clientes
	mutex sync.Mutex
}

// NewHub cria um novo Hub
func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		clients:    make(map[*websocket.Conn]bool),
	}
}

// GetUpgrader retorna um upgrader de WebSocket com buffers adequados
func GetUpgrader() websocket.Upgrader {
	return websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		// Permite todas as origens (para desenvolvimento)
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
}

// Run inicia o hub
func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.register:
			h.mutex.Lock()
			h.clients[conn] = true
			h.mutex.Unlock()
			log.Println("Cliente conectado.")

			// Envia uma mensagem de boas-vindas ao novo cliente
			welcomeMsg := ServerMessage{Type: "system", Payload: "Conectado ao WebSocket do Go!"}
			jsonMsg, _ := json.Marshal(welcomeMsg)
			if err := conn.WriteMessage(websocket.TextMessage, jsonMsg); err != nil {
				log.Println("Erro ao enviar msg de boas-vindas:", err)
			}

		case conn := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
				log.Println("Cliente desconectado.")
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.Lock()
			for conn := range h.clients {
				if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
					log.Printf("Erro ao transmitir: %v. Removendo cliente.", err)
					// Se houver erro, remove o cliente (pode estar desconectado)
					conn.Close()
					delete(h.clients, conn)
				}
			}
			h.mutex.Unlock()
		}
	}
}

// Broadcast transmite uma mensagem para todos os clientes conectados
func (h *Hub) Broadcast(message []byte) {
	h.broadcast <- message
}

// Register registra um novo cliente
func (h *Hub) Register(conn *websocket.Conn) {
	h.register <- conn
}

// Unregister desregistra um cliente
func (h *Hub) Unregister(conn *websocket.Conn) {
	h.unregister <- conn
}
