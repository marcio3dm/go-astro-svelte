package handlers

import (
	"backend/hub" // Importação crucial
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// ClientMessage define a estrutura de mensagens vindas DO cliente PARA o servidor
type ClientMessage struct {
	Action  string `json:"action"`
	Payload string `json:"payload"`
}

var upgrader = hub.GetUpgrader()

// ServeWs lida com conexões websocket do peer.
func ServeWs(hub *hub.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// Registra o novo cliente no hub
	hub.Register(conn)

	// Inicia o "read pump" em uma nova goroutine para este cliente
	go readPump(hub, conn)
	// (O writePump é tratado implicitamente pelo hub.Run() ao iterar sobre os clientes)
}

// readPump bombeia mensagens do cliente para o hub.
func readPump(h *hub.Hub, conn *websocket.Conn) {
	// Garante que o cliente seja desregistrado e a conexão fechada ao sair
	defer func() {
		h.Unregister(conn)
		conn.Close()
	}()

	conn.SetReadLimit(512) // Define um limite de tamanho para as mensagens

	for {
		// Lê a mensagem como JSON
		var msg ClientMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Erro de websocket: %v", err)
			}
			break // Sai do loop se o cliente fechar a conexão ou houver erro
		}

		// Processa a mensagem com base na Ação
		switch msg.Action {
		case "private":
			// Ação "private": Apenas loga no console do Go
			log.Printf("[Mensagem Privada Recebida]: %s", msg.Payload)

			// Envia uma confirmação de volta apenas para este cliente
			confirmMsg := hub.ServerMessage{
				Type:    "system",
				Payload: "Sua mensagem privada foi recebida pelo servidor.",
			}
			jsonConfirm, _ := json.Marshal(confirmMsg)
			if err := conn.WriteMessage(websocket.TextMessage, jsonConfirm); err != nil {
				log.Println("Erro ao enviar confirmação privada:", err)
				break
			}

		case "broadcast":
			// Ação "broadcast": Remonta a mensagem como JSON e envia para o hub
			log.Printf("[Mensagem Broadcast Recebida]: %s", msg.Payload)

			// Cria uma mensagem de servidor para retransmitir
			broadcastMsg := hub.ServerMessage{
				Type:    "broadcast",
				Payload: msg.Payload,
			}
			jsonBroadcast, _ := json.Marshal(broadcastMsg)

			// Envia para o hub transmitir para todos
			h.Broadcast(jsonBroadcast)

		default:
			log.Printf("Ação desconhecida: %s", msg.Action)
		}
	}
}
