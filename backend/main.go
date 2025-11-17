package main

import (
	"backend/handlers" // Importa nossos handlers
	"backend/hub"      // Importa nosso hub
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// ListItem define a estrutura de um item na lista grande
type ListItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	SKU  string `json:"sku"`
}

// handleApiData: Handler para a API GET simples
func handleApiData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*") // Permite CORS

	// JSON estático simples
	response := map[string]string{
		"message":   "Esta é uma API estática simples vinda do Go.",
		"timestamp": time.Now().Format(time.RFC3339),
	}
	json.NewEncoder(w).Encode(response)
}

// handleLargeList: Handler para a API GET de carga
func handleLargeList(w http.ResponseWriter, r *http.Request) {
	// Configura headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Lê o parâmetro 'size' da query
	sizeStr := r.URL.Query().Get("size")
	size, err := strconv.Atoi(sizeStr)
	if err != nil || size <= 0 {
		size = 10000 // Padrão de 10.000 se não for válido
	}

	log.Printf("Gerando lista grande com %d itens...", size)

	// Gera a lista
	list := make([]ListItem, size)
	for i := 0; i < size; i++ {
		list[i] = ListItem{
			ID:   i + 1,
			Name: fmt.Sprintf("Item %d", i+1),
			// Gera um SKU aleatório
			SKU: fmt.Sprintf("SKU-%d-%d", rand.Intn(1000), rand.Intn(9999)),
		}
	}

	log.Printf("Lista com %d itens gerada. Enviando JSON.", size)

	// Codifica e envia a lista como JSON
	if err := json.NewEncoder(w).Encode(list); err != nil {
		http.Error(w, "Erro ao gerar JSON", http.StatusInternalServerError)
		log.Printf("Erro ao codificar JSON da lista grande: %v", err)
	}

	log.Printf("Envio da lista com %d itens concluído.", size)
}

// simulateRealTimeEvents envia uma mensagem de "status" para o hub a cada 2 segundos
func simulateRealTimeEvents(h *hub.Hub) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Cria a mensagem de status
		statusPayload := fmt.Sprintf("Backend OK às %s", time.Now().Format("15:04:05"))
		msg := hub.ServerMessage{
			Type:    "status",
			Payload: statusPayload,
		}

		// Serializa para JSON
		jsonMsg, err := json.Marshal(msg)
		if err != nil {
			log.Println("Erro ao serializar mensagem de status:", err)
			continue
		}

		// Envia para o broadcast do hub
		h.Broadcast(jsonMsg)
	}
}

func main() {
	// Inicializa o hub do WebSocket
	wsHub := hub.NewHub()
	go wsHub.Run()

	// Inicia o simulador de eventos em tempo real
	go simulateRealTimeEvents(wsHub)

	// Cria o multiplexador de rotas
	mux := http.NewServeMux()

	// 1. Servir o Site Estático (que ainda vamos criar)
	// Aponta para a pasta 'dist' do frontend
	fs := http.FileServer(http.Dir("../frontend/dist"))
	mux.Handle("/", fs)

	// 2. Servir a API WebSocket
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServeWs(wsHub, w, r)
	})

	// 3. Servir a API REST Simples
	mux.HandleFunc("/api/data", handleApiData)

	// 4. Servir a API REST de Carga
	mux.HandleFunc("/api/large-list", handleLargeList)

	// Inicia o servidor
	port := "8080"
	log.Printf("Servidor Go iniciado na porta %s", port)
	log.Println("Servindo frontend de: ../frontend/dist")
	log.Println("Servindo WebSocket em: /ws")
	log.Println("Servindo APIs em: /api/*")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Erro ao iniciar servidor: ", err)
	}
}
