package internal

import "fmt"

type ContaBancaria struct {
	numero  int
	saldo   float64
	titular *Cliente
	banco   *Banco
}

func NewContaBancaria(numero int, titular *Cliente, banco *Banco, saldoInicial float64) (*ContaBancaria, error) {
	if err := validaNumeroConta(numero); err != nil {
		return nil, err
	}
	if err := validaBanco(banco); err != nil {
		return nil, err
	}
	saldoInicial = validaSaldoInicial(saldoInicial)
	conta := &ContaBancaria{
		numero:  numero,
		saldo:   saldoInicial,
		titular: titular,
		banco:   banco,
	}
	err := banco.AdicionaConta(conta)
	if err != nil {
		return nil, err
	}
	return conta, nil
}

func (c *ContaBancaria) Numero() int {
	return c.numero
}

func (c *ContaBancaria) Deposita(valor float64) {
	if valor > 0 {
		c.saldo += valor
	}
}

func (c *ContaBancaria) Saca(valor float64) {
	if valor > 0 && c.saldo >= valor {
		c.saldo -= valor
	}
}

func (c *ContaBancaria) ConsultaSaldo() float64 {
	return c.saldo
}

func (c *ContaBancaria) Titular() *Cliente {
	return c.titular
}

func (c *ContaBancaria) Banco() *Banco {
	return c.banco
}

func (c *ContaBancaria) EstaAtiva() bool {
	return c.saldo > 0
}

func validaNumeroConta(numero int) error {
	if numero <= 0 {
		return fmt.Errorf("numero da conta invalido")
	}
	return nil
}

func validaBanco(banco *Banco) error {
	if banco == nil {
		return fmt.Errorf("um banco deve ser informado ao criar a conta")
	}
	return nil
}

func validaSaldoInicial(saldo float64) float64 {
	if saldo < 0 {
		return 0.0
	}
	return saldo
}
