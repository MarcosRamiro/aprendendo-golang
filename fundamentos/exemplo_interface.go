package fundamentos

import (
	"fmt"
)

func CalcularSoma(a, b int) int {
	return a + b
}

type Pessoa struct {
	Nome  string
	Idade int
}

type Atleta interface {
	Correr() string
}

func (p *Pessoa) Correr() string {
	return fmt.Sprintf("%s está correndo!", p.Nome)
}

func RunInterface() {
	p := &Pessoa{
		Nome:  "João",
		Idade: 25,
	}

	slice := []Atleta{p}

	m := &Pessoa{
		Nome:  "Maria",
		Idade: 30,
	}

	slice = append(slice, m)

	for _, atleta := range slice {
		pessoaQueCorre(atleta)
	}
}

func pessoaQueCorre(p Atleta) {
	fmt.Println(p.Correr())
}
