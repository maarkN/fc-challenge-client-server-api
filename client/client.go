// client.go
//
// Cliente que solicita a cotação USD-BRL ao servidor local (/cotacao),
// respeitando um timeout de 300ms via context, e grava o valor atual do
// câmbio (campo "bid") no arquivo cotacao.txt no formato:
//
//	Dólar: {valor}
//
// Caso o timeout de 300ms seja excedido, o erro é logado no console.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	urlServidor    = "http://localhost:8080/cotacao"
	timeoutCliente = 300 * time.Millisecond
	arquivoSaida   = "cotacao.txt"
)

// cotacao representa o payload retornado pelo servidor. Só precisamos do bid,
// mas os demais campos são ignorados sem erro caso venham no JSON.
type cotacao struct {
	Bid string `json:"bid"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), timeoutCliente)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlServidor, nil)
	if err != nil {
		log.Fatalf("erro ao montar requisição: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatalf("timeout de %v excedido ao aguardar a resposta do servidor: %v", timeoutCliente, err)
		}
		log.Fatalf("erro ao chamar o servidor: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		corpo, _ := io.ReadAll(resp.Body)
		log.Fatalf("servidor retornou status %d: %s", resp.StatusCode, string(corpo))
	}

	var c cotacao
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		log.Fatalf("erro ao decodificar a resposta do servidor: %v", err)
	}

	conteudo := fmt.Sprintf("Dólar: %s", c.Bid)
	if err := os.WriteFile(arquivoSaida, []byte(conteudo), 0o644); err != nil {
		log.Fatalf("erro ao gravar %s: %v", arquivoSaida, err)
	}

	log.Printf("cotação salva em %s -> %q", arquivoSaida, conteudo)
}
