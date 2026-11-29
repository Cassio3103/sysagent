package servidor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Cassio3103/sysagent/internal/coletor"
)

const tamanhoMaximoCorpo = 1 << 20

type Armazenamento interface {
	Salvar(contexto context.Context, a coletor.Amostra) (bool, error)
	Verificar(contexto context.Context) error
}

type Servidor struct {
	armazenamento Armazenamento
}

func Novo(armazenamento Armazenamento) *Servidor {
	return &Servidor{armazenamento: armazenamento}
}

func (s *Servidor) Rotas() http.Handler {
	roteador := http.NewServeMux()
	roteador.HandleFunc("POST /amostras", s.receberAmostra)
	roteador.HandleFunc("GET /saude", s.saude)
	return roteador
}

func (s *Servidor) receberAmostra(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, tamanhoMaximoCorpo)

	var amostra coletor.Amostra
	if err := json.NewDecoder(r.Body).Decode(&amostra); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}
	if erro := validar(amostra); erro != nil {
		http.Error(w, erro.Error(), http.StatusUnprocessableEntity)
		return
	}

	inserida, err := s.armazenamento.Salvar(r.Context(), amostra)
	if err != nil {
		log.Printf("erro ao salvar amostra: %v", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	if inserida {
		w.WriteHeader(http.StatusCreated) // 201: amostra nova
	} else {
		w.WriteHeader(http.StatusOK) // 200: já existia (reenvio)
	}
}

func (s *Servidor) saude(w http.ResponseWriter, r *http.Request) {
	contexto, cancelar := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancelar()

	if err := s.armazenamento.Verificar(contexto); err != nil {
		http.Error(w, "banco indisponível", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "ok")
}

func validar(a coletor.Amostra) error {
	if a.IDAgente == "" {
		return errors.New("id_agente é obrigatório")
	}
	if a.DataHora.IsZero() {
		return errors.New("data_hora é obrigatória")
	}
	if a.MemTotalKB == 0 {
		return errors.New("mem_total_kb deve ser maior que zero")
	}
	return nil
}
