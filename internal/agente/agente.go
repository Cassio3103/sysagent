package agente

import (
	"context"
	"fmt"
	"log"
	"strings"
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
	amostra, err := coletor.Coletar(idAgente)
	if err != nil {
		log.Printf("erro na coleta: %v", err)
		return
	}
	imprimirResumo(amostra)
}

func imprimirResumo(a coletor.Amostra) {
	var b strings.Builder
	fmt.Fprintf(&b, "CPU %5.1f%% | Mem %5.1f%% | Disco %5.1f%% | ativo %ds\n",
		a.CPUPercentual, a.MemUsadaPercentual, a.DiscoUsadoPercentual, a.TempoAtivoSegundos)
	for _, p := range a.Processos {
		fmt.Fprintf(&b, "  PID %-7d %-16s CPU %6.1f%%  RSS %8d KB  threads %3d\n",
			p.PID, p.Nome, p.CPUPercentual, p.MemRSSKB, p.Threads)
	}
	b.WriteString("------------------------------------------------------------")
	log.Println(b.String())
}
