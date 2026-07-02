// server.go
//
// Servidor HTTP que expõe o endpoint /cotacao na porta 8080.
//
// Ao receber uma requisição ele:
//  1. Consome a API de câmbio (USD-BRL) com timeout de 200ms via context.
//  2. Persiste a cotação em um banco SQLite com timeout de 10ms via context.
//  3. Devolve o resultado da cotação em JSON para o cliente.
//
// Qualquer estouro de timeout (API ou banco) é logado no console.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

const (
	enderecoAPI    = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	timeoutAPI     = 200 * time.Millisecond // limite para chamar a API externa
	timeoutBanco   = 10 * time.Millisecond  // limite para persistir no banco
	enderecoServer = ":8080"
	arquivoBanco   = "cotacoes.db"
)

// USDBRL representa o objeto retornado pela API awesomeapi para o par USD-BRL.
type USDBRL struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

// respostaAPI é o envelope da resposta da API externa: {"USDBRL": {...}}.
type respostaAPI struct {
	USDBRL USDBRL `json:"USDBRL"`
}

func main() {
	db, err := conectarBanco(arquivoBanco)
	if err != nil {
		log.Fatalf("erro ao inicializar o banco de dados: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", handlerCotacao(db))

	log.Printf("servidor ouvindo em http://localhost%s/cotacao", enderecoServer)
	if err := http.ListenAndServe(enderecoServer, mux); err != nil {
		log.Fatalf("erro ao subir o servidor: %v", err)
	}
}

// handlerCotacao trata as requisições de /cotacao.
func handlerCotacao(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// O context da requisição é a raiz para os timeouts de API e banco.
		ctx := r.Context()

		cotacao, err := buscarCotacao(ctx)
		if err != nil {
			log.Printf("erro ao buscar cotação na API externa: %v", err)
			http.Error(w, "erro ao buscar cotação", http.StatusInternalServerError)
			return
		}

		// A persistência não deve impedir a resposta ao cliente: em caso de
		// erro (ex.: timeout do banco), apenas logamos e seguimos.
		if err := salvarCotacao(ctx, db, cotacao.USDBRL); err != nil {
			log.Printf("erro ao persistir cotação no banco: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(cotacao.USDBRL); err != nil {
			log.Printf("erro ao escrever resposta: %v", err)
		}
	}
}

// buscarCotacao chama a API externa respeitando o timeout de 200ms.
func buscarCotacao(ctx context.Context) (*respostaAPI, error) {
	ctx, cancel := context.WithTimeout(ctx, timeoutAPI)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, enderecoAPI, nil)
	if err != nil {
		return nil, fmt.Errorf("montando requisição: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("timeout de %v excedido ao chamar a API de câmbio: %w", timeoutAPI, err)
		}
		return nil, fmt.Errorf("chamando API de câmbio: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API de câmbio retornou status %d", resp.StatusCode)
	}

	var dados respostaAPI
	if err := json.NewDecoder(resp.Body).Decode(&dados); err != nil {
		return nil, fmt.Errorf("decodificando resposta da API: %w", err)
	}
	return &dados, nil
}

// salvarCotacao grava a cotação no SQLite respeitando o timeout de 10ms.
func salvarCotacao(ctx context.Context, db *sql.DB, c USDBRL) error {
	ctx, cancel := context.WithTimeout(ctx, timeoutBanco)
	defer cancel()

	const query = `
		INSERT INTO cotacoes (code, codein, name, high, low, bid, ask, create_date, registrado_em)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.ExecContext(ctx, query,
		c.Code, c.Codein, c.Name, c.High, c.Low, c.Bid, c.Ask, c.CreateDate,
		time.Now().Format(time.RFC3339Nano),
	)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("timeout de %v excedido ao persistir a cotação: %w", timeoutBanco, err)
		}
		return fmt.Errorf("executando insert: %w", err)
	}
	return nil
}

// conectarBanco abre (ou cria) o banco SQLite e garante a existência da tabela.
func conectarBanco(caminho string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", caminho)
	if err != nil {
		return nil, err
	}

	const criarTabela = `
		CREATE TABLE IF NOT EXISTS cotacoes (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			code          TEXT,
			codein        TEXT,
			name          TEXT,
			high          TEXT,
			low           TEXT,
			bid           TEXT,
			ask           TEXT,
			create_date   TEXT,
			registrado_em TEXT
		)`

	// A criação da tabela usa um timeout próprio e generoso (não faz parte da
	// operação de persistência de cada cotação).
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.ExecContext(ctx, criarTabela); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
