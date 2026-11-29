package coletor

import (
	"os"
	"testing"
)

// Valores fixos: utime=100, stime=50, threads=3, rss=2500 páginas.
func montarStat(nome string) string {
	return "1234 (" + nome + ") S 1 1234 1234 34816 1234 4194304 1500 0 0 0 100 50 0 0 20 0 3 0 5000 12345678 2500"
}

func TestInterpretarStat(t *testing.T) {
	casos := []struct {
		descricao string
		nome      string
	}{
		{"nome simples", "bash"},
		{"nome com espaço", "Web Content"},
		{"nome com parênteses", "a (b)"},
	}

	for _, c := range casos {
		t.Run(c.descricao, func(t *testing.T) {
			foto, err := interpretarStat(1234, montarStat(c.nome))
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if foto.nome != c.nome {
				t.Errorf("nome: obtido %q, esperado %q", foto.nome, c.nome)
			}
			if foto.ticks != 150 {
				t.Errorf("ticks: obtido %d, esperado 150", foto.ticks)
			}
			if foto.threads != 3 {
				t.Errorf("threads: obtido %d, esperado 3", foto.threads)
			}
			esperadoRSS := uint64(2500) * uint64(os.Getpagesize()) / 1024
			if foto.rssKB != esperadoRSS {
				t.Errorf("rssKB: obtido %d, esperado %d", foto.rssKB, esperadoRSS)
			}
		})
	}
}

func TestInterpretarStatInvalido(t *testing.T) {
	invalidos := map[string]string{
		"sem parênteses": "1234 bash S 1 2 3",
		"poucos campos":  "1234 (bash) S 1 2 3",
	}

	for descricao, texto := range invalidos {
		t.Run(descricao, func(t *testing.T) {
			if _, err := interpretarStat(1234, texto); err == nil {
				t.Error("esperava erro, mas veio nil")
			}
		})
	}
}
