package metricas

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/Cassio3103/sysagent/internal/coletor"
)

func amostraDeTeste() coletor.Amostra {
	return coletor.Amostra{
		IDAgente:             "agente-teste",
		NomeHost:             "maquina",
		DataHora:             time.Unix(1700000000, 0).UTC(),
		CPUPercentual:        50,
		MemTotalKB:           1000,
		MemDisponivelKB:      400,
		MemUsadaPercentual:   60,
		DiscoTotalBytes:      1000,
		DiscoUsadoBytes:      200,
		DiscoUsadoPercentual: 20,
		TempoAtivoSegundos:   120,
		Processos: []coletor.Processo{
			{PID: 1, Nome: "chrome", CPUPercentual: 10, MemRSSKB: 100, Threads: 2},
			{PID: 2, Nome: "chrome", CPUPercentual: 5, MemRSSKB: 50, Threads: 3},
			{PID: 3, Nome: "java", CPUPercentual: 20, MemRSSKB: 200, Threads: 10},
		},
	}
}

// valores devolve as séries de uma métrica, indexadas pelos rótulos
// (por exemplo "nome=chrome;").
func valores(t *testing.T, m *Metricas, nome string) map[string]float64 {
	t.Helper()
	familias, err := m.registro.Gather()
	if err != nil {
		t.Fatalf("erro ao coletar métricas: %v", err)
	}
	resultado := map[string]float64{}
	for _, familia := range familias {
		if familia.GetName() != nome {
			continue
		}
		for _, metrica := range familia.GetMetric() {
			chave := ""
			for _, rotulo := range metrica.GetLabel() {
				chave += rotulo.GetName() + "=" + rotulo.GetValue() + ";"
			}
			resultado[chave] = metrica.GetGauge().GetValue()
		}
	}
	return resultado
}

func TestSemAmostraNaoExpoeMetricasDaMaquina(t *testing.T) {
	m := Novo()

	if obtido := valores(t, m, "sysagent_cpu_utilizacao_ratio"); len(obtido) != 0 {
		t.Errorf("esperava nenhuma série antes da primeira amostra, obtido %v", obtido)
	}
}

func TestConversoesDeUnidade(t *testing.T) {
	m := Novo()
	m.AtualizarAmostra(amostraDeTeste())

	casos := []struct {
		metrica  string
		chave    string
		esperado float64
	}{
		{"sysagent_cpu_utilizacao_ratio", "", 0.5},
		{"sysagent_memoria_total_bytes", "", 1000 * 1024},
		{"sysagent_memoria_disponivel_bytes", "", 400 * 1024},
		{"sysagent_memoria_utilizacao_ratio", "", 0.6},
		{"sysagent_disco_utilizacao_ratio", "ponto_montagem=/;", 0.2},
		{"sysagent_tempo_ativo_segundos", "", 120},
		{"sysagent_ultima_coleta_timestamp_segundos", "", 1700000000},
	}

	for _, c := range casos {
		obtido, existe := valores(t, m, c.metrica)[c.chave]
		if !existe {
			t.Errorf("%s: série %q não encontrada", c.metrica, c.chave)
			continue
		}
		if obtido != c.esperado {
			t.Errorf("%s: obtido %v, esperado %v", c.metrica, obtido, c.esperado)
		}
	}
}

func TestProcessosComMesmoNomeSaoSomados(t *testing.T) {
	m := Novo()
	m.AtualizarAmostra(amostraDeTeste())

	cpu := valores(t, m, "sysagent_processo_cpu_ratio")
	if cpu["nome=chrome;"] != 0.15 {
		t.Errorf("cpu do chrome: obtido %v, esperado 0.15", cpu["nome=chrome;"])
	}
	if cpu["nome=java;"] != 0.2 {
		t.Errorf("cpu do java: obtido %v, esperado 0.2", cpu["nome=java;"])
	}

	memoria := valores(t, m, "sysagent_processo_memoria_rss_bytes")
	if memoria["nome=chrome;"] != 150*1024 {
		t.Errorf("memória do chrome: obtido %v, esperado %v", memoria["nome=chrome;"], 150*1024)
	}

	threads := valores(t, m, "sysagent_processo_threads")
	if threads["nome=chrome;"] != 5 {
		t.Errorf("threads do chrome: obtido %v, esperado 5", threads["nome=chrome;"])
	}
}

func TestProcessoQueSaiDaListaSomeDasMetricas(t *testing.T) {
	m := Novo()
	m.AtualizarAmostra(amostraDeTeste())

	segunda := amostraDeTeste()
	segunda.Processos = []coletor.Processo{{PID: 3, Nome: "java", CPUPercentual: 20, MemRSSKB: 200, Threads: 10}}
	m.AtualizarAmostra(segunda)

	cpu := valores(t, m, "sysagent_processo_cpu_ratio")
	if _, existe := cpu["nome=chrome;"]; existe {
		t.Error("o chrome saiu da lista, mas ainda aparece nas métricas")
	}
	if _, existe := cpu["nome=java;"]; !existe {
		t.Error("o java deveria continuar nas métricas")
	}
}

func TestRegistrarColeta(t *testing.T) {
	m := Novo()

	m.RegistrarColeta(time.Second, nil)
	m.RegistrarColeta(2*time.Second, errTeste{})

	if obtido := testutil.ToFloat64(m.coletas); obtido != 2 {
		t.Errorf("coletas: obtido %v, esperado 2", obtido)
	}
	if obtido := testutil.ToFloat64(m.coletasErros); obtido != 1 {
		t.Errorf("coletas com erro: obtido %v, esperado 1", obtido)
	}
}

type errTeste struct{}

func (errTeste) Error() string { return "erro de teste" }
