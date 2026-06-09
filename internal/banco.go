package internal

import (
	"fmt"
)

type numeroConta int

type Banco struct {
	nome   string
	codigo int
	contas map[numeroConta]*ContaBancaria
}

func NewBanco(nome string, codigo int) (*Banco, error) {
	if err := validaNomeBanco(nome); err != nil {
		return nil, err
	}
	if err := validaCodigo(codigo); err != nil {
		return nil, err
	}
	return &Banco{nome: nome, codigo: codigo, contas: make(map[numeroConta]*ContaBancaria)}, nil
}

func (b *Banco) Nome() string {
	return b.nome
}

func (b *Banco) Codigo() int {
	return b.codigo
}

func (b *Banco) AdicionaConta(conta *ContaBancaria) error {
	if _, exists := b.contas[numeroConta(conta.Numero())]; exists {
		return fmt.Errorf("Já existe uma conta com este número neste banco")
	}
	b.contas[numeroConta(conta.Numero())] = conta
	return nil
}

func (b *Banco) RemoveConta(numero int) error {
	if _, err := b.BuscaConta(numero); err != nil {
		return err
	}
	delete(b.contas, numeroConta(numero))
	return nil
}

func (b *Banco) BuscaConta(numero int) (*ContaBancaria, error) {
	conta, exists := b.contas[numeroConta(numero)]
	if !exists {
		return nil, fmt.Errorf("conta com o número informado não existe neste banco")
	}
	return conta, nil
}

func (b *Banco) QuantidadeContas() int {
	return len(b.contas)
}

func (b *Banco) ListaContas() []*ContaBancaria {
	contas := make([]*ContaBancaria, 0, 5)
	for _, conta := range b.contas {
		contas = append(contas, conta)
	}
	return contas
}

func (b *Banco) SaldoTotal() float64 {
	var saldo float64
	for _, conta := range b.contas {
		saldo += conta.ConsultaSaldo()
	}
	return saldo
}

func validaNomeBanco(nome string) error {
	if nome == "" {
		return fmt.Errorf("o nome do banco não pode ser vazio")
	}
	if len(nome) < 3 {
		return fmt.Errorf("o nome do banco deve possuir pelo menos 3 caracteres")
	}
	return nil
}

func validaCodigo(codigo int) error {
	if codigo <= 0 {
		return fmt.Errorf("código do banco inválido")
	}
	return nil
}
