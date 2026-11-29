package config

import (
	"os"
	"strconv"
	"time"
)

// Configuracao pega as configurações do agente.
type Configuracao struct {
	IDAgente  string
	Intervalo time.Duration
}

/*Carregar lê a configuração a partir de variáveis de ambiente, usando valores padrão quando elas não estão definidas.*/
func Carregar() Configuracao {
	nomeHost, _ := os.Hostname()
	return Configuracao{
		IDAgente:  textoDoAmbiente("AGENTE_ID", nomeHost),
		Intervalo: segundosDoAmbiente("AGENTE_INTERVALO_SEGUNDOS", 5),
	}
}

func textoDoAmbiente(chave, padrao string) string {
	if valor := os.Getenv(chave); valor != "" {
		return valor
	}
	return padrao
}

func segundosDoAmbiente(chave string, padraoSegundos int) time.Duration {
	if valor := os.Getenv(chave); valor != "" {
		if n, err := strconv.Atoi(valor); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return time.Duration(padraoSegundos) * time.Second
}
