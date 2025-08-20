package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

type Server struct {
	db *sql.DB
}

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

type Response struct {
	USDBRL USDBRL `json:"USDBRL"`
}

type CotacaoDolar struct {
	Dolar float64 `json:"dolar"`
}

func main() {
	db, err := sql.Open("sqlite", "cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = criarBanco(db)
	if err != nil {
		log.Fatal(err)
	}

	server := &Server{db: db}

	http.HandleFunc("/cotacao", server.cotacaoHandler)

	log.Println("Servidor escutando na porta 8080...")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}

func criarBanco(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS cotacao (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bid TEXT,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	return err
}

func inserirCotacao(ctx context.Context, db *sql.DB, bid string) error {
	done := make(chan error, 1)
	go func() {
		_, err := db.ExecContext(ctx, "INSERT INTO cotacao (bid) VALUES (?)", bid)
		done <- err
	}()

	select {
	case <-ctx.Done():
		log.Println("Timeout ao salvar cotação no banco")
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (s *Server) cotacaoHandler(w http.ResponseWriter, r *http.Request) {
	timeoutAPI := 200 * time.Millisecond
	timeoutDB := 10 * time.Millisecond

	w.Header().Set("Content-Type", "application/json")
	log.Println("Requisição iniciada")

	cotacao, err := cotacaoDolarComTimeout(timeoutAPI)
	if err != nil {
		http.Error(w, "Erro ao buscar a cotação do dólar", http.StatusInternalServerError)
		return
	}

	ctxDB, cancelDB := context.WithTimeout(context.Background(), timeoutDB)
	defer cancelDB()

	err = inserirCotacao(ctxDB, s.db, cotacao.Bid)
	if err != nil {
		log.Println("Erro ao salvar cotação no banco:", err)
	}

	w.Write([]byte(fmt.Sprintf(`{"dolar": %s}`, cotacao.Bid)))
	log.Println("Requisição finalizada")
}

func cotacaoDolarComTimeout(timeout time.Duration) (USDBRL, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		fmt.Println("Erro ao fazer a requisição:", err)
		return USDBRL{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Println("Timeout ao fazer a requisição:", err)
			return USDBRL{}, err
		}
		fmt.Println("Erro ao fazer a requisição:", err)
		return USDBRL{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Erro ao ler a resposta:", err)
		return USDBRL{}, err
	}

	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Println("Erro ao fazer unmarshal:", err)
		return USDBRL{}, err
	}

	fmt.Println("Cotação do Dólar:", response.USDBRL.Bid)

	return response.USDBRL, nil
}
