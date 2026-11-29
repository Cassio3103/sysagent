package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Cassio3103/sysagent/internal/config"
	"github.com/Cassio3103/sysagent/internal/servidor"
)

func main() {
	cfg := config.CarregarServidor()

	contexto, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := servidor.ExecutarServidor(contexto, cfg)
	parar()

	if err != nil {
		log.Fatalf("erro: %v", err)
	}
}
