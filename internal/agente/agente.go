package agente

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Cassio3103/sysagent/internal/coletor"
	"github.com/Cassio3103/sysagent/internal/config"
	"github.com/Cassio3103/sysagent/internal/metricas"
)

// Com intervalo de 5 s, 120 amostras cobrem 10 minutos de servidor fora do ar.
const capacidadeFila = 120

func Executar(contexto context.Context, cfg config.Configuracao) {
	log.Printf("agente %q iniciado (intervalo: %s)", cfg.IDAgente, cfg.Intervalo)

	m := metricas.Novo()
	metricasFinalizado := iniciarMetricas(contexto, cfg.MetricasEndereco, m)

	var fila chan coletor.Amostra
	envioFinalizado := make(chan struct{})

	if cfg.URLServidor != "" {
		fila = make(chan coletor.Amostra, capacidadeFila)
		env := novoEnviador(cfg.URLServidor)
		log.Printf("enviando amostras para %s", cfg.URLServidor)
		go func() {
			defer close(envioFinalizado)
			env.rodar(contexto, fila)
		}()
	} else {
		close(envioFinalizado)
		log.Println("AGENTE_URL_SERVIDOR não definida: modo somente terminal")
	}

	temporizador := time.NewTicker(cfg.Intervalo)
	defer temporizador.Stop()

	coletarEProcessar(cfg.IDAgente, fila, m)

	for {
		select {
		case <-contexto.Done():
			log.Println("sinal recebido, encerrando agente...")
			<-envioFinalizado
			<-metricasFinalizado
			return
		case <-temporizador.C:
			coletarEProcessar(cfg.IDAgente, fila, m)
		}
	}
}

func coletarEProcessar(idAgente string, fila chan coletor.Amostra, m *metricas.Metricas) {
	inicio := time.Now()
	amostra, erro := coletor.Coletar(idAgente)
	m.RegistrarColeta(time.Since(inicio), erro)
	if erro != nil {
		log.Printf("erro na coleta: %v", erro)
		return
	}
	m.AtualizarAmostra(amostra)
	imprimirResumo(amostra)
	if fila != nil {
		enfileirar(fila, amostra)
	}
}

// Se a fila estiver cheia, descarta a mais antiga: dado recente vale mais
// que dado velho, e a memória não pode crescer sem limite.
func enfileirar(fila chan coletor.Amostra, a coletor.Amostra) {
	for {
		select {
		case fila <- a:
			return
		default:
			select {
			case <-fila:
				log.Println("fila cheia: amostra mais antiga descartada")
			default:
			}
		}
	}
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
