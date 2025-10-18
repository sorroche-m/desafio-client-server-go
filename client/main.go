package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Cotacao struct {
	Dolar float64 `json:"dolar"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		panic(err)

	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Println("Timeout ao fazer a requisição:", err)
		}
		panic(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}

	var cotacao Cotacao
	err = json.Unmarshal(body, &cotacao)
	if err != nil {
		panic(err)
	}

	const layout = "02/01/2006 15:04:05 -0700" 
	agoraLocal := time.Now()
	dataHoraCotacao := agoraLocal.Format(layout)

	fileContent := fmt.Sprintf("Data e Hora da última Cotação: %s\nDólar: %.2f\n", dataHoraCotacao, cotacao.Dolar)
	
	err = os.WriteFile("cotacao.txt", []byte(fileContent), 0644)
	if err != nil {
		panic(err)
	}
	
	log.Println("Cotação salva com sucesso em cotacao.txt")
}
