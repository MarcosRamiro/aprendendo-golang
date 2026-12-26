package fundamentos

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func Principal() {
	db, err := conectarDB()
	if err != nil {
		fmt.Println("Erro ao abrir o banco de dados:", err)
		return
	}
	defer db.Close()

	err = criarTabela(db)
	if err != nil {
		fmt.Println("Erro ao criar tabela:", err)
		return
	}

	err = inserirPessoa(db, "João", 30)
	if err != nil {
		fmt.Printf("Erro ao inserir pessoa: %v", err)
		return
	}

	err = inserirPessoa(db, "Maria", 25)
	if err != nil {
		fmt.Printf("Erro ao inserir pessoa: %v", err)
		return
	}

	fmt.Println("Pessoas inseridas com sucesso!")

	fmt.Println("Selecionando pessoas...")

	pessoas, err := selecionarPessoas(db)
	if err != nil {
		fmt.Printf("Erro ao selecionar pessoas: %v", err)
		return
	}

	for _, p := range pessoas {
		fmt.Printf("Pessoa: %s, Idade: %d\n", p.Nome, p.Idade)
	}

	count, err := contarPessoas(db)
	if err != nil {
		fmt.Printf("Erro ao contar pessoas: %v", err)
		return
	}

	fmt.Printf("Total de pessoas: %d\n", count)

	if count >= 100 {
		if err := deletarPessoas(db); err != nil {
			fmt.Printf("Erro ao deletar pessoas: %v", err)
			return
		}
		fmt.Println("Pessoas deletadas com sucesso!")
	}

	fmt.Println("Processamento concluído com sucesso!")
}

func selecionarPessoas(db *sql.DB) ([]Pessoa, error) {
	query := "SELECT nome, idade FROM pessoas;"
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("erro ao selecionar pessoas: %w", err)
	}
	defer rows.Close()

	var pessoas []Pessoa
	for rows.Next() {
		var p Pessoa
		if err := rows.Scan(&p.Nome, &p.Idade); err != nil {
			return nil, fmt.Errorf("erro ao escanear pessoa: %w", err)
		}
		pessoas = append(pessoas, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar sobre as linhas: %w", err)
	}

	return pessoas, nil
}

func conectarDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "pessoas.db")
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar ao banco de dados: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("erro ao verificar conexão com o banco de dados: %w", err)
	}

	return db, nil
}

func criarTabela(db *sql.DB) error {

	fmt.Println("Criando tabela no banco de dados...")

	query := `
	CREATE TABLE IF NOT EXISTS pessoas (
		id SERIAL PRIMARY KEY,
		nome VARCHAR(100) NOT NULL,
		idade INT NOT NULL
	);
	`
	_, err := db.Exec(query)

	if err != nil {
		return fmt.Errorf("erro ao criar tabela: %w", err)
	}

	fmt.Println("Tabela criada com sucesso!")

	return nil
}

func inserirPessoa(db *sql.DB, nome string, idade int) error {

	query := "INSERT INTO pessoas (nome, idade) VALUES (?, ?);"

	_, err := db.Exec(query, nome, idade)
	if err != nil {
		return fmt.Errorf("erro ao inserir pessoa: %w", err)
	}

	return nil
}

func contarPessoas(db *sql.DB) (int, error) {

	query := "SELECT COUNT(*) FROM pessoas;"

	var count int

	err := db.QueryRow(query).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("erro ao contar pessoas: %w", err)
	}

	return count, nil
}

func deletarPessoas(db *sql.DB) error {
	query := "DELETE FROM pessoas;"
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("erro ao deletar pessoas: %w", err)
	}
	return nil
}

func Add(a, b int) int {
	return a + b
}
