package internal

import (
	"fmt"
	"regexp"
	"strings"
)

type Cliente struct {
	nome     string
	cpf      string
	telefone string
	email    string
}

func NewCliente(nome, cpf, telefone, email string) (*Cliente, error) {
	if err := validaNomeCliente(nome); err != nil {
		return nil, err
	}
	if err := validaCpf(cpf); err != nil {
		return nil, err
	}
	if err := validaTelefone(telefone); err != nil {
		return nil, err
	}
	if err := validaEmail(email); err != nil {
		return nil, err
	}
	return &Cliente{
		nome:     nome,
		cpf:      cpf,
		telefone: telefone,
		email:    email,
	}, nil
}

func (c *Cliente) Nome() string {
	return c.nome
}

func (c *Cliente) Cpf() string {
	return c.cpf
}

func (c *Cliente) Telefone() string {
	return c.telefone
}

func (c *Cliente) Email() string {
	return c.email
}

func (c *Cliente) AlteraTelefone(telefone string) {
	c.telefone = telefone
}

func (c *Cliente) AlteraEmail(email string) {
	c.email = email
}

func validaNomeCliente(nome string) error {
	if nome == "" {
		return fmt.Errorf("o nome do cliente não pode ser vazio")
	}
	if len(nome) < 5 {
		return fmt.Errorf("o nome do cliente deve possuir ao menos 5 caracteres")
	}
	return nil
}

func validaCpf(cpf string) error {
	if cpf == "" {
		return fmt.Errorf("o cpf deve ser informado")
	}
	re := regexp.MustCompile(`^(?:[.-]*\d){11}[.-]*$`)
	if !re.MatchString(cpf) {
		return fmt.Errorf("cpf com formato invalido")
	}
	return nil
}

func validaTelefone(telefone string) error {
	if telefone == "" {
		return nil
	}
	if len(telefone) < 10 || len(telefone) > 11 {
		return fmt.Errorf("telefone com formato invalido")
	}
	return nil
}

func validaEmail(email string) error {
	if email == "" {
		return nil
	}
	if !strings.Contains(email, "@") {
		return fmt.Errorf("formato do email invalido")
	}
	return nil
}
