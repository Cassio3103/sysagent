package coletor

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const quantidadeProcessos = 5

const ticksPorSegundo = 100

type Processo struct {
	PID           int     `json:"pid"`
	Nome          string  `json:"nome"`
	CPUPercentual float64 `json:"cpu_percentual"`
	MemRSSKB      uint64  `json:"mem_rss_kb"`
	Threads       int     `json:"threads"`
}

type resultadoProcessos struct {
	processos []Processo
	err       error
}

type fotoProcesso struct {
	nome    string
	ticks   uint64 // utime + stime
	rssKB   uint64
	threads int
}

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

func lerStatProcesso(pid int) (fotoProcesso, error) {
	dados, erro := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if erro != nil {
		return fotoProcesso{}, erro
	}
	return interpretarStat(pid, string(dados))
}

func interpretarStat(pid int, texto string) (fotoProcesso, error) {
	inicio := strings.IndexByte(texto, '(')
	fim := strings.LastIndexByte(texto, ')')
	if inicio < 0 || fim < inicio {
		return fotoProcesso{}, fmt.Errorf("formato inesperado em /proc/%d/stat", pid)
	}
	nome := texto[inicio+1 : fim]

	campos := strings.Fields(texto[fim+1:])
	if len(campos) < 22 {
		return fotoProcesso{}, fmt.Errorf("campos insuficientes em /proc/%d/stat", pid)
	}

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
