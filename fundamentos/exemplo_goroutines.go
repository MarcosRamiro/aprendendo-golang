package fundamentos

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	_ "modernc.org/sqlite" // registra o driver "sqlite"
)

type Response struct {
	Latitude             float64 `json:"latitude"`
	Longitude            float64 `json:"longitude"`
	GenerationtimeMs     float64 `json:"generationtime_ms"`
	UtcOffsetSeconds     int     `json:"utc_offset_seconds"`
	Timezone             string  `json:"timezone"`
	TimezoneAbbreviation string  `json:"timezone_abbreviation"`
	Elevation            float64 `json:"elevation"`
	CurrentUnits         struct {
		Time          string `json:"time"`
		Interval      string `json:"interval"`
		Temperature2m string `json:"temperature_2m"`
	} `json:"current_units"`
	Current struct {
		Time          string  `json:"time"`
		Interval      int     `json:"interval"`
		Temperature2m float64 `json:"temperature_2m"`
	} `json:"current"`
}

type Leitura struct {
	Item        int
	Temperatura float64
}

func abrirBanco() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "temperaturas.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS temperaturas (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			item        INTEGER NOT NULL,
			temperatura REAL    NOT NULL,
			criado_em   DATETIME DEFAULT CURRENT_TIMESTAMP
		)`)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func salvar(db *sql.DB, l Leitura) error {
	_, err := db.Exec(
		"INSERT INTO temperaturas (item, temperatura) VALUES (?, ?)",
		l.Item, l.Temperatura,
	)
	return err
}

func listar(db *sql.DB) error {
	rows, err := db.Query("SELECT id, item, temperatura, criado_em FROM temperaturas ORDER BY id DESC LIMIT 10")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, item int
		var temp float64
		var criadoEm string
		if err := rows.Scan(&id, &item, &temp, &criadoEm); err != nil {
			return err
		}
		log.Printf("id=%d item=%d temp=%.2f em=%s", id, item, temp, criadoEm)
	}
	return rows.Err()
}

func RunGoroutines() error {
	inicio := time.Now()

	db, err := abrirBanco()
	if err != nil {
		return fmt.Errorf("erro ao abrir banco: %w", err)
	}
	defer db.Close()

	ch := make(chan Leitura, 5)
	var wg sync.WaitGroup

	for i := range 5 {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			processar(ch, v)
		}(i)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	// só esta goroutine escreve no banco
	for l := range ch {
		if err := salvar(db, l); err != nil {
			log.Printf("Erro ao salvar item %d: %v", l.Item, err)
			continue
		}
		log.Printf("Item %d salvo. Temperatura: %.2f", l.Item, l.Temperatura)
	}

	if err := listar(db); err != nil {
		log.Printf("Erro ao listar: %v", err)
	}

	log.Printf("Tempo de execução: %s\n", time.Since(inicio))
	return nil
}

// coordenadas de cidades diferentes para cada goroutine fazer uma requisição distinta
var cidades = [5][2]float64{
	{-23.3053, -45.9658}, // São José dos Campos
	{-23.5505, -46.6333}, // São Paulo
	{-22.9068, -43.1729}, // Rio de Janeiro
	{-25.4284, -49.2733}, // Curitiba
	{-30.0346, -51.2177}, // Porto Alegre
}

var client = &http.Client{Timeout: 10 * time.Second}

func processar(ch chan<- Leitura, i int) {
	lat, lon := cidades[i][0], cidades[i][1]
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m&timezone=America/Sao_Paulo",
		lat, lon,
	)

	res, err := client.Get(url)
	if err != nil {
		log.Printf("Erro ao processar item %d: %v\n", i, err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Printf("item %d: status inesperado %d\n", i, res.StatusCode)
		return
	}

	var data Response
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		log.Printf("Erro ao decodificar resposta do item %d: %v\n", i, err)
		return
	}
	// garante leitura total do corpo para reutilizar a conexão (keep-alive)
	io.Copy(io.Discard, res.Body)

	ch <- Leitura{Item: i, Temperatura: data.Current.Temperature2m}
}
