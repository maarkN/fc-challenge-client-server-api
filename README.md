# Desafio Client-Server-API (Go)

_Código para o desafio do curso FullCycle Go Expert_

Dois serviços em Go que trocam informações respeitando limites estritos de
tempo (timeouts via `context`):

- **`server/server.go`** — servidor HTTP na porta `8080` com o endpoint
  `/cotacao`. Consome a API de câmbio USD-BRL, persiste cada cotação em SQLite
  e devolve o resultado em JSON.
- **`client/client.go`** — cliente que pede a cotação ao servidor e grava o
  valor do dólar em `cotacao.txt`.

## Regras de timeout

| Operação                       | Onde        | Timeout |
| ------------------------------ | ----------- | ------- |
| Chamar a API de câmbio externa | `server.go` | 200ms   |
| Persistir a cotação no SQLite  | `server.go` | 10ms    |
| Receber a resposta do servidor | `client.go` | 300ms   |

Se qualquer timeout for excedido, o erro é logado no console do respectivo
serviço.

## Requisitos

- [Go 1.26+](https://go.dev/dl/)
- Acesso à internet (para a API `economia.awesomeapi.com.br`)

O banco SQLite usa o driver **puro em Go** [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite),
portanto **não é necessário CGO nem compilador C**.

## Como rodar

Baixe as dependências (uma vez):

```bash
go mod tidy
```

### 1. Suba o servidor

Em um terminal:

```bash
go run ./server
```

Saída esperada:

```
servidor ouvindo em http://localhost:8080/cotacao
```

O servidor cria o arquivo `cotacoes.db` (SQLite) e registra cada cotação
recebida na tabela `cotacoes`.

### 2. Rode o cliente

Em **outro** terminal:

```bash
go run ./client
```

O cliente faz a requisição a `http://localhost:8080/cotacao`, extrai o campo
`bid` e grava o arquivo `cotacao.txt` no formato:

```
Dólar: 5.2209
```

> Dica: `cotacao.txt` é criado no diretório de onde você executa o cliente.
> Rodando com `go run ./client`, o arquivo aparece na raiz do projeto.

## Testando os timeouts

- **API (200ms):** com uma conexão lenta/instável, o servidor loga
  `timeout de 200ms excedido ao chamar a API de câmbio` e responde `500`.
- **Banco (10ms):** o limite é propositalmente curto; se a escrita no SQLite
  estourar, o servidor loga `timeout de 10ms excedido ao persistir a cotação`
  e **ainda assim** devolve a cotação ao cliente (a persistência não bloqueia a
  resposta).
- **Cliente (300ms):** se o servidor demorar, o cliente loga
  `timeout de 300ms excedido ao aguardar a resposta do servidor`.

## Estrutura

```
.
├── client/
│   └── client.go      # cliente HTTP + gravação de cotacao.txt
├── server/
│   └── server.go      # servidor HTTP + API externa + SQLite
├── go.mod
├── go.sum
└── README.md
```
