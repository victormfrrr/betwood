package main

import (
	"log"
	"net/http"
	"os"

	"github.com/betwood/betwood-go/internal/handlers"
	"github.com/betwood/betwood-go/pkg/arbitrage"
	"github.com/gorilla/mux"
)

func main() {
	// Inicializa serviços
	arbService := arbitrage.NewService()

	// Configura handlers
	arbHandler := handlers.NewArbitrageHandler(arbService)

	// Configura rotas
	r := mux.NewRouter()

	// Rotas de API
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/arbitrages", arbHandler.GetArbitrages).Methods("GET")
	api.HandleFunc("/arbitrages/calculate", arbHandler.CalculateStakes).Methods("POST")
	api.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")

	// Servir arquivos estáticos do frontend React
	fs := http.FileServer(http.Dir("static"))
	r.PathPrefix("/").Handler(fs)

	// Configura servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🏹 Servidor Betwood iniciado na porta %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
