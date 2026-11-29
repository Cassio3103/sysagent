package servidor

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Cassio3103/sysagent/internal/armazenamento"
	"github.com/Cassio3103/sysagent/internal/config"
)

const tempoMaximoDesligamento = 5 * time.Second

func ExecutarServidor(contexto context.Context, cfg config.ConfiguracaoServidor) error {
	banco, err := armazenamento.Conectar(contexto, cfg.URLBanco)
	if err != nil {
		return fmt.Errorf("iniciando servidor: %w", err)
	}
	defer banco.Fechar()

	srv := &http.Server{
		Addr:              cfg.Endereco,
		Handler:           Novo(banco).Rotas(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	desligado := make(chan struct{})
	go func() {
		defer close(desligado)
		<-contexto.Done()
		contextoDesligar, cancelar := context.WithTimeout(context.Background(), tempoMaximoDesligamento)
		defer cancelar()
		if err := srv.Shutdown(contextoDesligar); err != nil {
			log.Printf("erro ao desligar o servidor: %v", err)
		}
	}()

	log.Printf("servidor ouvindo em %s", cfg.Endereco)
	err = srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("servidor HTTP: %w", err)
	}
	<-desligado
	log.Println("servidor encerrado")
	return nil
}
