package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Cassio3103/sysagent/internal/agente"
	"github.com/Cassio3103/sysagent/internal/config"
)

func main() {
	configuracao := config.Carregar()

	// systemd encerra serviços enviando SIGTERM; Ctrl+C envia SIGINT.
	contexto, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	agente.Executar(contexto, configuracao)
}
