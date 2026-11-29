package coletor

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// quantidadeProcessos é quantos processos entram na amostra
// (os maiores consumidores de CPU).
const quantidadeProcessos = 5

// ticksPorSegundo é a unidade em que o kernel conta o tempo de CPU em
// /proc/<pid>/stat (USER_HZ). Na prática, vale 100 em praticamente todo Linux.
const ticksPorSegundo = 100

// Processo descreve um processo em execução.
type Processo struct {
	PID           int     `json:"pid"`
	Nome          string  `json:"nome"`
	CPUPercentual float64 `json:"cpu_percentual"`
	MemRSSKB      uint64  `json:"mem_rss_kb"`
	Threads       int     `json:"threads"`
}

// resultadoProcessos carrega o que a goroutine de coleta devolve.
type resultadoProcessos struct {
	processos []Processo
	err       error
}

// fotoProcesso guarda o que lemos de /proc/<pid>/stat em um instante.
type fotoProcesso struct {
	nome    string
	ticks   uint64 // utime + stime
	rssKB   uint64
	threads int
}

// coletarProcessos mede o uso de CPU de todos os processos durante a
// janela informada e devolve os que mais consomem.
func coletarProcessos(quantidade int, janela time.Duration) ([]Processo, error) {
	antes, err := fotografarProcessos()
	if err != nil {
		return nil, err
	}
	inicio := time.Now()
	time.Sleep(janela)
	depois, err := fotografarProcessos()
	if err != nil {
		return nil, err
	}
	decorrido := time.Since(inicio).Seconds()

	processos := make([]Processo, 0, len(depois))
	for pid, foto := range depois {
		var percentual float64
		anterior, existia := antes[pid]
		if existia && foto.ticks >= anterior.ticks {
			ticksUsados := foto.ticks - anterior.ticks
			percentual = float64(ticksUsados) / ticksPorSegundo / decorrido * 100
		}
		processos = append(processos, Processo{
			PID:           pid,
			Nome:          foto.nome,
			CPUPercentual: arredondar(percentual),
			MemRSSKB:      foto.rssKB,
			Threads:       foto.threads,
		})
	}

	// Mais CPU primeiro. em caso de serem iguais, mais memória primeiro.
	sort.Slice(processos, func(i, j int) bool {
		if processos[i].CPUPercentual != processos[j].CPUPercentual {
			return processos[i].CPUPercentual > processos[j].CPUPercentual
		}
		return processos[i].MemRSSKB > processos[j].MemRSSKB
	})
	if len(processos) > quantidade {
		processos = processos[:quantidade]
	}
	return processos, nil
}

// fotografarProcessos lê /proc/<pid>/stat de todos os processos vivos.
func fotografarProcessos() (map[int]fotoProcesso, error) {
	entradas, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("lendo /proc: %w", err)
	}

	fotos := make(map[int]fotoProcesso)
	for _, entrada := range entradas {
		pid, err := strconv.Atoi(entrada.Name())
		if err != nil {
			continue // o nome não é um número, logo não é um processo
		}
		foto, err := lerStatProcesso(pid)
		if err != nil {
			continue // o processo pode ter terminado durante a leitura
		}
		fotos[pid] = foto
	}
	return fotos, nil
}

// lerStatProcesso interpreta /proc/<pid>/stat.
func lerStatProcesso(pid int) (fotoProcesso, error) {
	dados, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return fotoProcesso{}, err
	}
	texto := string(dados)

	// O nome fica entre parênteses e pode conter espaços e até parênteses,
	// então procuramos o primeiro "(" e o ÚLTIMO ")".
	inicio := strings.IndexByte(texto, '(')
	fim := strings.LastIndexByte(texto, ')')
	if inicio < 0 || fim < inicio {
		return fotoProcesso{}, fmt.Errorf("formato inesperado em /proc/%d/stat", pid)
	}
	nome := texto[inicio+1 : fim]

	// Depois do ")" os campos começam no número 3 da documentação,
	// então o campo N está no índice N-3.
	campos := strings.Fields(texto[fim+1:])
	if len(campos) < 22 {
		return fotoProcesso{}, fmt.Errorf("campos insuficientes em /proc/%d/stat", pid)
	}

	// Se alguma conversão falhar, o valor fica 0.
	utime, _ := strconv.ParseUint(campos[11], 10, 64)      // campo 14
	stime, _ := strconv.ParseUint(campos[12], 10, 64)      // campo 15
	threads, _ := strconv.Atoi(campos[17])                 // campo 20
	rssPaginas, _ := strconv.ParseUint(campos[21], 10, 64) // campo 24

	return fotoProcesso{
		nome:    nome,
		ticks:   utime + stime,
		rssKB:   rssPaginas * uint64(os.Getpagesize()) / 1024,
		threads: threads,
	}, nil
}
