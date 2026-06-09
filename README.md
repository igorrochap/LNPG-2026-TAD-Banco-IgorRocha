# Atividade LNPG - Tipos de Dados Abstratos - Cap. 11 

- Aluno: Igor Rocha Pereira
- Linguagem de programação: Go

### Discussão

Este projeto implementa uma pequena simulação bancária em Go com foco na modelagem das entidades principais do domínio e na aplicação de conceitos de orientação a objetos adaptados ao estilo da linguagem. A solução foi organizada em subprogramas que se complementam para separar responsabilidades e tornar o código mais legível. No arquivo `cmd/main.go`, o subprograma principal `main` coordena o fluxo geral da execução: cria o banco, monta a lista de clientes, abre contas, executa depósitos e saques aleatórios e, por fim, gera um relatório consolidado. Além dele, foram criados os subprogramas auxiliares `clientes`, `criaContaExistente`, `depositos`, `saques` e `relatorio`. Cada um existe para isolar uma etapa específica do processo. `clientes` centraliza a criação dos objetos `Cliente`; `criaContaExistente` demonstra a regra de unicidade do número da conta dentro do banco; `depositos` e `saques` simulam movimentações financeiras; e `relatorio` concentra a apresentação final das informações.

Os relacionamentos entre `Banco`, `Cliente` e `ContaBancaria` foram implementados de forma explícita nas estruturas do pacote `internal`. O `Banco` mantém um mapa de contas, o que permite registrar e localizar cada `ContaBancaria` pelo número. Já a `ContaBancaria` guarda duas referências importantes: uma para o seu `titular`, do tipo `*Cliente`, e outra para o `banco`, do tipo `*Banco`. Com isso, a conta funciona como ponto de ligação entre a instituição e o cliente. Em termos de modelagem, isso representa bem a ideia de que um cliente é dono de uma conta, enquanto a conta pertence a um banco específico. A associação é concluída no construtor `NewContaBancaria`, que não apenas cria a conta, mas também a adiciona imediatamente ao banco por meio do método `AdicionaConta`. Essa decisão ajuda a evitar objetos soltos, isto é, contas criadas sem vínculo efetivo com a instituição.

As regras de negócio que exigiram maior esforço de implementação foram as validações e a consistência mínima entre os objetos. O projeto valida nome e código do banco, nome e CPF do cliente, telefone e e-mail opcionais, número da conta, presença do banco na criação da conta, saldo inicial negativo e duplicidade de conta dentro do mesmo banco. Entre essas regras, a mais importante estruturalmente é a proibição de números de conta repetidos no mesmo banco, pois ela exige que o `Banco` controle seu conjunto de contas e rejeite novas inserções inválidas. Outra regra relevante é a proteção das operações financeiras: depósitos só ocorrem com valores positivos, e saques só acontecem quando o valor é positivo e o saldo é suficiente. Isso preserva a coerência do estado interno das contas sem espalhar verificações por todo o programa.

Os conceitos de encapsulamento e abstração aparecem com clareza na solução. O encapsulamento foi aplicado ao manter os atributos das estruturas com nomes iniciados em minúsculo, impedindo acesso direto fora do pacote e forçando o uso de métodos como `Nome`, `Codigo`, `Cpf`, `ConsultaSaldo`, `Deposita` e `Saca`. Dessa forma, o estado interno é protegido e as mudanças passam por pontos controlados. A abstração, por sua vez, aparece na forma como cada tipo representa uma ideia do domínio: `Banco` abstrai a instituição financeira e suas contas; `Cliente` abstrai os dados cadastrais do titular; e `ContaBancaria` abstrai o comportamento financeiro básico de uma conta. Assim, o programa não lida com dados soltos, mas com entidades que concentram significado e responsabilidade, deixando a solução mais próxima do problema real que se deseja representar.

## Como executar

Para executar o projeto, é necessário ter o Go instalado na máquina, em versão compatível com a definida no arquivo `go.mod`. Com o terminal aberto na raiz do projeto, basta executar o comando abaixo para compilar e rodar a aplicação:

```bash
go run ./cmd
```

Esse comando inicializa o banco, cria os clientes, abre as contas, realiza depósitos e saques aleatórios e, ao final, imprime um relatório com os dados do banco, das contas e do saldo total. Caso deseje apenas validar a compilação do projeto, também é possível utilizar:

```bash
go build ./...
```
