package main

import (
	"fmt"
	"log/slog"
	"math/rand/v2"

	"github.com/igorrochap/lnpg-2026-tad-banco-igorrocha/internal"
)

func main() {
	banco, _ := internal.NewBanco("Banco de Exemplo", 12345)
	clientes := clientes()
	contas := make([]*internal.ContaBancaria, 0, 4)

	for i, cliente := range clientes {
		conta, _ := internal.NewContaBancaria(i+1, cliente, banco, 0.0)
		contas = append(contas, conta)
	}

	criaContaExistente(clientes[0], banco)

	depositos(contas)
	saques(contas)

	relatorio(banco)
}

func clientes() []*internal.Cliente {
	cliente1, _ := internal.NewCliente("Jose Silva", "14134926068", "", "joaosilva@teste.com")
	cliente2, _ := internal.NewCliente("Maria Santos", "80959317058", "", "maria@teste.com")
	cliente3, _ := internal.NewCliente("John Doe", "82222365040", "", "")
	return []*internal.Cliente{
		cliente1,
		cliente2,
		cliente3,
	}
}

func criaContaExistente(cliente *internal.Cliente, banco *internal.Banco) {
	numeroExistente := 2
	_, err := internal.NewContaBancaria(numeroExistente, cliente, banco, 0.0)
	if err != nil {
		slog.Warn("", "aviso", err, "numero da conta", numeroExistente)
	}
}

func depositos(contas []*internal.ContaBancaria) {
	for i := 0; i < 5; i++ {
		idx := rand.IntN(len(contas))
		conta := contas[idx]
		valor := float64(rand.IntN(1000000)) / 100.0
		conta.Deposita(valor)
		slog.Info("deposito", "conta", conta.Numero(), "valor", valor)
	}
}

func saques(contas []*internal.ContaBancaria) {
	for i := 0; i < 5; i++ {
		idx := rand.IntN(len(contas))
		conta := contas[idx]
		valor := float64(rand.IntN(100000)) / 100.0
		conta.Saca(valor)
		slog.Info("saque", "conta", conta.Numero(), "valor", valor)
	}
}

func relatorio(banco *internal.Banco) {
	fmt.Println()
	fmt.Printf("BANCO: %s | CÓDIGO: %d | CONTAS: %d\n", banco.Nome(), banco.Codigo(), banco.QuantidadeContas())

	contas := banco.ListaContas()
	for _, conta := range contas {
		fmt.Printf("CONTA Nº %d -> TITULAR: %s | CPF: %s | SALDO: %.2f\n",
			conta.Numero(), conta.Titular().Nome(), conta.Titular().Cpf(), conta.ConsultaSaldo(),
		)
	}
	fmt.Printf("SALDO TOTAL: %.2f\n", banco.SaldoTotal())
}
