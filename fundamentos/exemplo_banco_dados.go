package fundamentos

import (
	"database/sql"
	"fmt"
	"log/slog"

	_ "modernc.org/sqlite"
)

type ExemploDB struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewExemploDB(logger *slog.Logger) *ExemploDB {
	return &ExemploDB{
		db:     nil,
		logger: logger,
	}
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

func (e *ExemploDB) Run() error {
	db, err := conectarDB()
	if err != nil {
		e.logger.Error("Erro ao abrir o banco de dados", "erro", err)
		return err
	}
	e.db = db
	defer e.db.Close()

	err = e.criarTabela()
	if err != nil {
		e.logger.Error("Erro ao criar tabela", "erro", err)
		return err
	}

	err = e.inserirPessoa("João", 30)
	if err != nil {
		e.logger.Error("Erro ao inserir pessoa", "erro", err)
		return err
	}

	err = e.inserirPessoa("Maria", 25)
	if err != nil {
		e.logger.Error("Erro ao inserir pessoa", "erro", err)
		return err
	}

	e.logger.Info("Pessoas inseridas com sucesso!")

	fmt.Println("Selecionando pessoas...")

	pessoas, err := e.selecionarPessoas()
	if err != nil {
		e.logger.Error("Erro ao selecionar pessoas", "erro", err)
		return err
	}

	for _, p := range pessoas {
		e.logger.Info("Pessoa encontrada", "nome", p.Nome, "idade", p.Idade)
	}

	count, err := e.contarPessoas()
	if err != nil {
		e.logger.Error("Erro ao contar pessoas", "erro", err)
		return err
	}

	e.logger.Info("Total de pessoas", "count", count)

	if count >= 100 {
		if err := e.deletarPessoas(); err != nil {
			e.logger.Error("Erro ao deletar pessoas", "erro", err)
			return err
		}
		e.logger.Info("Pessoas deletadas com sucesso!")
	}

	e.logger.Info("Processamento concluído com sucesso!")

	return nil
}

func (e *ExemploDB) selecionarPessoas() ([]Pessoa, error) {
	query := "SELECT nome, idade FROM pessoas;"
	rows, err := e.db.Query(query)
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

func (e *ExemploDB) criarTabela() error {

	e.logger.Info("Criando tabela no banco de dados...")

	query := `
	CREATE TABLE IF NOT EXISTS pessoas (
		id SERIAL PRIMARY KEY,
		nome VARCHAR(100) NOT NULL,
		idade INT NOT NULL
	);
	`
	_, err := e.db.Exec(query)

	if err != nil {
		return fmt.Errorf("erro ao criar tabela: %w", err)
	}

	e.logger.Info("Tabela criada com sucesso!")

	return nil
}

func (e *ExemploDB) inserirPessoa(nome string, idade int) error {

	query := "INSERT INTO pessoas (nome, idade) VALUES (?, ?);"

	_, err := e.db.Exec(query, nome, idade)
	if err != nil {
		return fmt.Errorf("erro ao inserir pessoa: %w", err)
	}

	return nil
}

func (e *ExemploDB) contarPessoas() (int, error) {

	query := "SELECT COUNT(*) FROM pessoas;"

	var count int

	err := e.db.QueryRow(query).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("erro ao contar pessoas: %w", err)
	}

	return count, nil
}

func (e *ExemploDB) deletarPessoas() error {
	query := "DELETE FROM pessoas;"
	_, err := e.db.Exec(query)
	if err != nil {
		return fmt.Errorf("erro ao deletar pessoas: %w", err)
	}
	return nil
}

func Add(a, b int) int {
	return a + b
}
