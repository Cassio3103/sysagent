package coletor

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
)

// Amostra representa as métricas do sistema em um instante.
type Amostra struct {
	IDAgente             string     `json:"id_agente"`
	NomeHost             string     `json:"nome_host"`
	DataHora             time.Time  `json:"data_hora"`
	CPUPercentual        float64    `json:"cpu_percentual"`
	MemTotalKB           uint64     `json:"mem_total_kb"`
	MemDisponivelKB      uint64     `json:"mem_disponivel_kb"`
	MemUsadaKB           uint64     `json:"mem_usada_kb"`
	MemUsadaPercentual   float64    `json:"mem_usada_percentual"`
	DiscoTotalBytes      uint64     `json:"disco_total_bytes"`
	DiscoUsadoBytes      uint64     `json:"disco_usado_bytes"`
	DiscoUsadoPercentual float64    `json:"disco_usado_percentual"`
	TempoAtivoSegundos   uint64     `json:"tempo_ativo_segundos"`
	Processos            []Processo `json:"processos"`
}

// Coletar /* Essa função lê as métricas atuais. Leva cerca de 1 segundo, porque a
func Coletar(idAgente string) (Amostra, error) {
	a := Amostra{IDAgente: idAgente, DataHora: time.Now().UTC()}

	info, err := host.Info()
	if err != nil {
		return a, fmt.Errorf("host: %w", err)
	}
	a.NomeHost = info.Hostname
	a.TempoAtivoSegundos = info.Uptime

	// Os processos são medidos em paralelo com a CPU: as duas medições
	// precisam de uma janela de 1 segundo, então esperamos 1 s no total
	// em vez de 2 s. O canal tem capacidade 1 para a goroutine nunca ficar
	// presa enviando o resultado, mesmo que esta função retorne antes.
	canal := make(chan resultadoProcessos, 1)
	go func() {
		processos, err := coletarProcessos(quantidadeProcessos, time.Second)
		canal <- resultadoProcessos{processos: processos, err: err}
	}()

	percentuais, err := cpu.Percent(time.Second, false)
	if err != nil {
		return a, fmt.Errorf("cpu: %w", err)
	}
	if len(percentuais) > 0 {
		a.CPUPercentual = arredondar(percentuais[0])
	}

	total, disponivel, err := lerMemInfo()
	if err != nil {
		return a, fmt.Errorf("memoria: %w", err)
	}
	a.MemTotalKB = total
	a.MemDisponivelKB = disponivel
	if total > disponivel { // proteção contra subtração negativa em uint64
		a.MemUsadaKB = total - disponivel
	}
	a.MemUsadaPercentual = arredondar(float64(a.MemUsadaKB) / float64(total) * 100)

	uso, err := disk.Usage("/")
	if err != nil {
		return a, fmt.Errorf("disco: %w", err)
	}
	a.DiscoTotalBytes = uso.Total
	a.DiscoUsadoBytes = uso.Used
	a.DiscoUsadoPercentual = arredondar(uso.UsedPercent)

	// Espera a goroutine de processos terminar e recolhe o resultado.
	resultado := <-canal
	if resultado.err != nil {
		return a, fmt.Errorf("processos: %w", resultado.err)
	}
	a.Processos = resultado.processos

	return a, nil
}

// Arredonda log para 2 casas decimais.
func arredondar(valor float64) float64 {
	return math.Round(valor*100) / 100
}

/*
lerMemInfo lê /proc/meminfo diretamente (Linux).
Usamos MemAvailable (e não MemFree), porque ela considera a memória
que o kernel pode liberar de cache quando algum processo precisar.
*/
func lerMemInfo() (totalKB, disponivelKB uint64, err error) {
	arquivo, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}
	defer arquivo.Close()

	leitor := bufio.NewScanner(arquivo)
	for leitor.Scan() {
		campos := strings.Fields(leitor.Text()) // ex.: "MemTotal: 16314044 kB"
		if len(campos) < 2 {
			continue
		}
		switch campos[0] {
		case "MemTotal:":
			totalKB, _ = strconv.ParseUint(campos[1], 10, 64)
		case "MemAvailable:":
			disponivelKB, _ = strconv.ParseUint(campos[1], 10, 64)
		}
	}
	if err := leitor.Err(); err != nil {
		return 0, 0, err
	}
	if totalKB == 0 {
		return 0, 0, fmt.Errorf("MemTotal não encontrado em /proc/meminfo")
	}
	return totalKB, disponivelKB, nil
}
