package metricas

import (
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Cassio3103/sysagent/internal/coletor"
)

const pontoMontagem = "/"

/* Quando o prometheus faz o scrape das métricas do SO, a colecao é atualizada*/
type colecaoAmostra struct {
	mu     sync.RWMutex
	ultima coletor.Amostra
	existe bool

	info              *prometheus.Desc
	ultimaColeta      *prometheus.Desc
	cpuUtilizacao     *prometheus.Desc
	memoriaTotal      *prometheus.Desc
	memoriaDisponivel *prometheus.Desc
	memoriaUtilizacao *prometheus.Desc
	discoTotal        *prometheus.Desc
	discoUsado        *prometheus.Desc
	discoUtilizacao   *prometheus.Desc
	tempoAtivo        *prometheus.Desc
	processoCPU       *prometheus.Desc
	processoMemoria   *prometheus.Desc
	processoThreads   *prometheus.Desc
}

// Pode receber 0, 1 ou n strings
func novaDescricao(nome, ajuda string, rotulos ...string) *prometheus.Desc {
	return prometheus.NewDesc("sysagent_"+nome, ajuda, rotulos, nil)
}

func novaColecaoAmostra() *colecaoAmostra {
	return &colecaoAmostra{
		info:              novaDescricao("info", "Informações do agente (valor sempre 1).", "id_agente", "nome_host"),
		ultimaColeta:      novaDescricao("ultima_coleta_timestamp_segundos", "Momento da última coleta (Unix, em segundos)."),
		cpuUtilizacao:     novaDescricao("cpu_utilizacao_ratio", "Utilização de CPU da máquina (0 a 1)."),
		memoriaTotal:      novaDescricao("memoria_total_bytes", "Memória total, em bytes."),
		memoriaDisponivel: novaDescricao("memoria_disponivel_bytes", "Memória disponível (MemAvailable), em bytes."),
		memoriaUtilizacao: novaDescricao("memoria_utilizacao_ratio", "Utilização de memória (0 a 1)."),
		discoTotal:        novaDescricao("disco_total_bytes", "Tamanho total do disco, em bytes.", "ponto_montagem"),
		discoUsado:        novaDescricao("disco_usado_bytes", "Espaço usado do disco, em bytes.", "ponto_montagem"),
		discoUtilizacao:   novaDescricao("disco_utilizacao_ratio", "Utilização do disco (0 a 1).", "ponto_montagem"),
		tempoAtivo:        novaDescricao("tempo_ativo_segundos", "Tempo desde a inicialização da máquina, em segundos."),
		processoCPU:       novaDescricao("processo_cpu_ratio", "CPU dos maiores consumidores, em fração de um núcleo.", "nome"),
		processoMemoria:   novaDescricao("processo_memoria_rss_bytes", "Memória residente dos maiores consumidores, em bytes.", "nome"),
		processoThreads:   novaDescricao("processo_threads", "Threads dos maiores consumidores.", "nome"),
	}
}

func (c *colecaoAmostra) definir(a coletor.Amostra) {
	c.mu.Lock()
	c.ultima = a
	c.existe = true
	c.mu.Unlock()
}

func (c *colecaoAmostra) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range []*prometheus.Desc{
		c.info, c.ultimaColeta, c.cpuUtilizacao,
		c.memoriaTotal, c.memoriaDisponivel, c.memoriaUtilizacao,
		c.discoTotal, c.discoUsado, c.discoUtilizacao, c.tempoAtivo,
		c.processoCPU, c.processoMemoria, c.processoThreads,
	} {
		ch <- d
	}
}

func (c *colecaoAmostra) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	a, existe := c.ultima, c.existe
	c.mu.RUnlock()
	if !existe {
		return
	}

	medidor := func(d *prometheus.Desc, valor float64, rotulos ...string) {
		ch <- prometheus.MustNewConstMetric(d, prometheus.GaugeValue, valor, rotulos...)
	}

	medidor(c.info, 1, a.IDAgente, a.NomeHost)
	medidor(c.ultimaColeta, float64(a.DataHora.UnixNano())/1e9)
	medidor(c.cpuUtilizacao, a.CPUPercentual/100)
	medidor(c.memoriaTotal, float64(a.MemTotalKB)*1024)
	medidor(c.memoriaDisponivel, float64(a.MemDisponivelKB)*1024)
	medidor(c.memoriaUtilizacao, a.MemUsadaPercentual/100)
	medidor(c.discoTotal, float64(a.DiscoTotalBytes), pontoMontagem)
	medidor(c.discoUsado, float64(a.DiscoUsadoBytes), pontoMontagem)
	medidor(c.discoUtilizacao, a.DiscoUsadoPercentual/100, pontoMontagem)
	medidor(c.tempoAtivo, float64(a.TempoAtivoSegundos))

	for nome, ag := range agruparPorNome(a.Processos) {
		// Rótulos precisam ser UTF-8 válido; o nome vem de /proc.
		nome = strings.ToValidUTF8(nome, "?")
		medidor(c.processoCPU, ag.cpuPercentual/100, nome)
		medidor(c.processoMemoria, float64(ag.memRSSKB)*1024, nome)
		medidor(c.processoThreads, float64(ag.threads), nome)
	}
}

type agregado struct {
	cpuPercentual float64
	memRSSKB      uint64
	threads       int
}

/* Vários processos podem ter o mesmo nome (como o chrome); somamos para
não gerar séries duplicadas e para não usar o PID como rótulo, o que
criaria séries novas a cada processo (alta cardinalidade).*/

func agruparPorNome(processos []coletor.Processo) map[string]agregado {
	resultado := make(map[string]agregado, len(processos))
	for _, p := range processos {
		a := resultado[p.Nome]
		a.cpuPercentual += p.CPUPercentual
		a.memRSSKB += p.MemRSSKB
		a.threads += p.Threads
		resultado[p.Nome] = a
	}
	return resultado
}
