package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Estrutura da resposta JSON
type Response struct {
	Nome    string `json:"nome"`
	Horario string `json:"horario"`
}

// Contador de requisições
var requestCounter = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total de requisições recebidas pela aplicação.",
	},
)

func projetoKorpHandler(w http.ResponseWriter, r *http.Request) {
	// Permite apenas método GET
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	// Incrementa o contador a cada requisição recebida
	requestCounter.Inc()

	// Cria a resposta com horário atual em UTC
	response := Response{
		Nome:    "Projeto Korp",
		Horario: time.Now().UTC().Format(time.RFC3339),
	}

	// Define que a resposta será JSON
	w.Header().Set("Content-Type", "application/json")

	// Retorna o JSON
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Registra o contador no Prometheus
	prometheus.MustRegister(requestCounter)

	// Endpoint principal do desafio
	http.HandleFunc("/projeto-korp", projetoKorpHandler)

	// Endpoint de métricas para o Prometheus
	http.Handle("/metrics", promhttp.Handler())

	// Sobe o servidor na porta 8080
	http.ListenAndServe(":8080", nil)
}