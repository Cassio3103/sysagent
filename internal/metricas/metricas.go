package metricas

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Cassio3103/sysagent/internal/coletor"
)

type Metricas struct {
	registro      *prometheus.Registry
	amostra       *colecaoAmostra
	coletas       prometheus.Counter
	coletasErros  prometheus.Counter
	coletaDuracao prometheus.Histogram
}

func Novo() *Metricas {
	registro := prometheus.NewRegistry()
	amostra := novaColecaoAmostra()
	registro.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		amostra,
	)

	fabrica := promauto.With(registro)
	return &Metricas{
		registro: registro,
		amostra:  amostra,
		coletas: fabrica.NewCounter(prometheus.CounterOpts{
			Name: "sysagent_coletas_total",
			Help: "Total de coletas realizadas pelo agente.",
		}),
		coletasErros: fabrica.NewCounter(prometheus.CounterOpts{
			Name: "sysagent_coletas_erros_total",
			Help: "Total de coletas que terminaram com erro.",
		}),
		coletaDuracao: fabrica.NewHistogram(prometheus.HistogramOpts{
			Name:    "sysagent_coleta_duracao_segundos",
			Help:    "Duração de cada coleta, em segundos.",
			Buckets: []float64{0.5, 1, 1.5, 2, 3, 5},
		}),
	}
}

func (m *Metricas) Handler() http.Handler {
	return promhttp.HandlerFor(m.registro, promhttp.HandlerOpts{})
}

func (m *Metricas) RegistrarColeta(duracao time.Duration, erro error) {
	m.coletas.Inc()
	m.coletaDuracao.Observe(duracao.Seconds())
	if erro != nil {
		m.coletasErros.Inc()
	}
}

func (m *Metricas) AtualizarAmostra(a coletor.Amostra) {
	m.amostra.definir(a)
}
