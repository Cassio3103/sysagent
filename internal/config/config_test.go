package config

import (
	"testing"
	"time"
)

func TestCarregarPadroes(t *testing.T) {
	t.Setenv("AGENTE_ID", "")
	t.Setenv("AGENTE_INTERVALO_SEGUNDOS", "")

	cfg := Carregar()

	if cfg.Intervalo != 5*time.Second {
		t.Errorf("intervalo padrão: obtido %s, esperado 5s", cfg.Intervalo)
	}
}

func TestCarregarValoresDoAmbiente(t *testing.T) {
	t.Setenv("AGENTE_ID", "meu-id")
	t.Setenv("AGENTE_INTERVALO_SEGUNDOS", "2")

	cfg := Carregar()

	if cfg.IDAgente != "meu-id" {
		t.Errorf("id: obtido %q, esperado %q", cfg.IDAgente, "meu-id")
	}
	if cfg.Intervalo != 2*time.Second {
		t.Errorf("intervalo: obtido %s, esperado 2s", cfg.Intervalo)
	}
}

func TestCarregarIntervaloInvalido(t *testing.T) {
	for _, valor := range []string{"abc", "0", "-3"} {
		t.Run(valor, func(t *testing.T) {
			t.Setenv("AGENTE_INTERVALO_SEGUNDOS", valor)

			cfg := Carregar()

			if cfg.Intervalo != 5*time.Second {
				t.Errorf("com %q: obtido %s, esperado o padrão de 5s", valor, cfg.Intervalo)
			}
		})
	}
}
