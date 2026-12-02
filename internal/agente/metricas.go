package agente

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Cassio3103/sysagent/internal/metricas"
)

/*Se falhar, gera um log*/
func iniciarMetricas(contexto context.Context, endereco string, m *metricas.Metricas) <-chan struct{} {
	finalizado := make(chan struct{})
	if endereco == "" {
		close(finalizado)
		return finalizado
	}

	roteador := http.NewServeMux()
	roteador.Handle("GET /metrics", m.Handler())
	srv := &http.Server{
		Addr:              endereco,
		Handler:           roteador,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("expondo métricas em %s (GET /metrics)", endereco)
	go func() {
		defer close(finalizado)

		falha := make(chan error, 1)
		go func() { falha <- srv.ListenAndServe() }()

		select {
		case <-contexto.Done():
			contextoDesligar, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancelar()
			_ = srv.Shutdown(contextoDesligar)
		case erro := <-falha:
			log.Printf("servidor de métricas parou: %v", erro)
		}
	}()
	return finalizado
}
