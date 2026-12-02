package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Configuracao struct {
	IDAgente         string
	Intervalo        time.Duration
	URLServidor      string
	MetricasEndereco string
}

type ConfiguracaoServidor struct {
	Endereco string
	URLBanco string
}

func Carregar() Configuracao {
	carregarArquivoEnv()
	nomeHost, _ := os.Hostname()
	return Configuracao{
		IDAgente:         textoDoAmbiente("AGENTE_ID", nomeHost),
		Intervalo:        segundosDoAmbiente("AGENTE_INTERVALO_SEGUNDOS", 5),
		URLServidor:      textoDoAmbiente("AGENTE_URL_SERVIDOR", ""),
		MetricasEndereco: textoDoAmbiente("AGENTE_METRICAS_ENDERECO", ""),
	}
}

func CarregarServidor() ConfiguracaoServidor {
	carregarArquivoEnv()
	return ConfiguracaoServidor{
		Endereco: textoDoAmbiente("SERVIDOR_ENDERECO", ":8080"),
		URLBanco: textoDoAmbiente("SERVIDOR_URL_BANCO",
			"postgres://sysagent:sysagent@localhost:5433/sysagent?sslmode=disable"),
	}
}

// Variáveis já definidas no ambiente têm prioridade sobre o arquivo.
func carregarArquivoEnv() {
	_ = godotenv.Load()
}

func textoDoAmbiente(chave, padrao string) string {
	if valor := os.Getenv(chave); valor != "" {
		return valor
	}
	return padrao
}

func segundosDoAmbiente(chave string, padraoSegundos int) time.Duration {
	if valor := os.Getenv(chave); valor != "" {
		if n, erro := strconv.Atoi(valor); erro == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return time.Duration(padraoSegundos) * time.Second
}
