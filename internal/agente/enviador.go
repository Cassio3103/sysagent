package agente

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Cassio3103/sysagent/internal/coletor"
)

const (
	esperaInicial = 1 * time.Second
	esperaMaxima  = 30 * time.Second
)

// Erro em que repetir o envio não adianta (o servidor rejeitou o conteúdo).
var erroPermanente = errors.New("rejeitada pelo servidor")

type enviador struct {
	urlAmostras string
	cliente     *http.Client
}

func novoEnviador(urlServidor string) *enviador {
	return &enviador{
		urlAmostras: strings.TrimRight(urlServidor, "/") + "/amostras",
		cliente:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (e *enviador) rodar(contexto context.Context, fila <-chan coletor.Amostra) {
	for {
		select {
		case <-contexto.Done():
			return
		case amostra := <-fila:
			e.enviarComRetry(contexto, amostra)
		}
	}
}

// A espera entre tentativas dobra a cada falha, até esperaMaxima, para não
// martelar um servidor que está se recuperando. Como o servidor ignora
// duplicatas por (id_agente, data_hora), reenviar é sempre seguro.
func (e *enviador) enviarComRetry(contexto context.Context, a coletor.Amostra) {
	espera := esperaInicial
	for tentativa := 1; ; tentativa++ {
		err := e.enviar(contexto, a)
		if err == nil {
			if tentativa > 1 {
				log.Printf("envio restabelecido após %d tentativas", tentativa)
			}
			return
		}
		if errors.Is(err, erroPermanente) {
			log.Printf("amostra descartada: %v", err)
			return
		}
		if contexto.Err() != nil {
			return
		}

		log.Printf("falha ao enviar (tentativa %d): %v; nova tentativa em %s", tentativa, err, espera)
		temporizador := time.NewTimer(espera)
		select {
		case <-contexto.Done():
			temporizador.Stop()
			return
		case <-temporizador.C:
		}
		espera = min(espera*2, esperaMaxima)
	}
}

func (e *enviador) enviar(contexto context.Context, a coletor.Amostra) error {
	corpo, err := json.Marshal(a)
	if err != nil {
		return fmt.Errorf("%w: serializando: %v", erroPermanente, err)
	}
	requisicao, err := http.NewRequestWithContext(contexto, http.MethodPost, e.urlAmostras, bytes.NewReader(corpo))
	if err != nil {
		return fmt.Errorf("%w: montando requisição: %v", erroPermanente, err)
	}
	requisicao.Header.Set("Content-Type", "application/json")

	resposta, err := e.cliente.Do(requisicao)
	if err != nil {
		return err
	}
	defer resposta.Body.Close()
	io.Copy(io.Discard, resposta.Body) // consumir o corpo permite reaproveitar a conexão

	codigo := resposta.StatusCode
	switch {
	case codigo == http.StatusOK || codigo == http.StatusCreated:
		return nil
	case codigo == http.StatusRequestTimeout || codigo == http.StatusTooManyRequests:
		return fmt.Errorf("servidor respondeu %d", codigo)
	case codigo >= 400 && codigo < 500:
		return fmt.Errorf("%w: status %d", erroPermanente, codigo)
	default:
		return fmt.Errorf("servidor respondeu %d", codigo)
	}
}
