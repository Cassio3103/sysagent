# sysagent

Agente em Go que coleta métricas do sistema (CPU, memória, disco, uptime e os processos que mais consomem CPU) em intervalos regulares e mostra um resumo no terminal. Cada amostra também é modelada em JSON, formato que será enviado ao servidor.

> Sistemas distribuídos e observabilidade.

## Bibliotecas

- [`gopsutil/v4`](https://github.com/shirou/gopsutil) (`cpu`, `disk`, `host`): lê as métricas do sistema operacional.
- Biblioteca padrão do Go: `context`, `os/signal`, `time`, `encoding/json`, entre outras.

A memória é lida diretamente de `/proc/meminfo`, sem biblioteca.

## Como executar

Requisitos: Linux, Go 1.21+ e Git.

```bash
git clone https://github.com/Cassio3103/sysagent.git
cd sysagent
go mod tidy
go run ./cmd/agente
```

Pressione `Ctrl+C` para encerrar.

## Configuração

Variáveis de ambiente opcionais:

| Variável | Padrão | Descrição |
|---|---|---|
| `AGENTE_ID` | hostname da máquina | Identificador do agente |
| `AGENTE_INTERVALO_SEGUNDOS` | `5` | Intervalo entre coletas, em segundos |

Podemos mudar para:
```bash
AGENTE_ID=meu-notebook AGENTE_INTERVALO_SEGUNDOS=2 go run ./cmd/agente
```

## Exemplo de saída

```text
2026/11/28 23:45:05 CPU  11.8% | Mem  52.8% | Disco  20.2% | ativo 29559s
  PID 5744    spotify          CPU   32.4%  RSS   450160 KB  threads  15
  PID 4072    gnome-shell      CPU   17.7%  RSS   462180 KB  threads  21
  PID 17086   java             CPU    5.9%  RSS  3617920 KB  threads 179
  PID 15029   ptyxis           CPU    4.9%  RSS   225528 KB  threads  13
  PID 14502   chrome           CPU    2.9%  RSS   594840 KB  threads  18
------------------------------------------------------------
```

Cada amostra é representada em JSON pela struct `Amostra`, com os campos `id_agente`, `nome_host`, `data_hora` (UTC), `cpu_percentual`, `mem_*`, `disco_*`, `tempo_ativo_segundos` e a lista `processos` (`pid`, `nome`, `cpu_percentual`, `mem_rss_kb`, `threads`).
`data_hora` está em UTC.

## Próximos passos

- [x] Coleta dos processos que mais consomem recursos (PID, nome, CPU e memória)
- [ ] Servidor em Go que recebe as amostras por `POST` e grava em PostgreSQL
- [ ] Envio com *retry* e buffer local, para não perder amostras se o servidor cair
- [ ] Execução como serviço `systemd`, com reinício automático
- [ ] Endpoint `/metrics` no formato do Prometheus, com painéis no Grafana
- [ ] Testes unitários e integração contínua (GitHub Actions)
- [ ] `Dockerfile` e `docker-compose.yml`
- [ ] Opção de envio por MQTT
- [ ] Suporte a Windows

## Autor

Cássio Ferreira, https://github.com/Cassio3103