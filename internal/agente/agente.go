package agente

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/Cassio3103/sysagent/internal/coletor"
	"github.com/Cassio3103/sysagent/internal/config"
)

// Executar roda o laço de coleta até o contexto ser cancelado.
func Executar(contexto context.Context, configuracao config.Configuracao) {
	log.Printf("agente %q iniciado (intervalo: %s)", configuracao.IDAgente, configuracao.Intervalo)

	temporizador := time.NewTicker(configuracao.Intervalo)
	defer temporizador.Stop()

	coletarEImprimir(configuracao.IDAgente) // primeira coleta imediata

	for {
		select {
		case <-contexto.Done():
			log.Println("sinal recebido, encerrando agente...")
			return
		case <-temporizador.C:
			coletarEImprimir(configuracao.IDAgente)
		}
	}
}

func coletarEImprimir(idAgente string) {
	amostra, erro := coletor.Coletar(idAgente)
	if erro != nil {
		log.Printf("erro na coleta: %v", erro)
		return
	}
	saida, erro := json.Marshal(amostra)
	if erro != nil {
		log.Printf("erro ao serializar: %v", erro)
		return
	}
	log.Println(string(saida))
}
