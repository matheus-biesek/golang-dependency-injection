# Dependency Inversion Principle (DIP) em Go

Este projeto demonstra a aplicação do **Dependency Inversion Principle (DIP)** usando Go através de um exemplo simples e didático: um sistema de cálculo de impostos com diferentes regimes tributários.

## O que é DIP?

O Dependency Inversion Principle estabelece que:

> **Módulos de alto nível não devem depender de módulos de baixo nível. Ambos devem depender de abstrações.**

Em Go, isso significa programar para **interfaces**, não para implementações concretas.

## Estrutura do Projeto

```
.
├── cmd/
│   └── main.go                    # Aplicação principal
├── tax/
│   └── tax.go                     # Interface Calculator (abstração)
├── internal/
│   ├── calculator/
│   │   ├── simples_nacional.go    # Implementação concreta 1
│   │   ├── lucro_presumido.go     # Implementação concreta 2
│   │   └── lucro_real.go          # Implementação concreta 3
│   └── factory/
│       └── calculator_factory.go  # Factory para injeção de dependência
└── .env.example
```

## Como Funciona

### 1. Abstração (Interface)

O arquivo [tax/tax.go](tax/tax.go) define a interface `Calculator`:

```go
type Calculator interface {
    Calculate(revenue float64) float64
    GetName() string
}
```

### 2. Implementações Concretas

Três implementações diferentes do cálculo de impostos:

- **Simples Nacional** (6% de alíquota)
- **Lucro Presumido** (11.33% de alíquota)
- **Lucro Real** (15% de alíquota)

Todas implementam a mesma interface `Calculator`.

### 3. Factory Pattern

O arquivo [internal/factory/calculator_factory.go](internal/factory/calculator_factory.go) cria a instância correta baseada na variável de ambiente `TAX_REGIME`.

### 4. Inversão de Dependência

O código em [cmd/main.go](cmd/main.go) **depende apenas da interface**, nunca das implementações concretas:

```go
calculator, err := factory.NewTaxCalculator()
// calculator é do tipo tax.Calculator (interface)

tax := calculator.Calculate(revenue)
```

## Como Executar

### 1. Clonar o repositório

```bash
git clone https://github.com/matheus-biesek/golang-dependency-injection.git
cd golang-dependency-injection
go mod tidy
```

### 2. Executar com diferentes regimes tributários

**Simples Nacional:**
```bash
TAX_REGIME=SIMPLES go run cmd/main.go
```

**Lucro Presumido:**
```bash
TAX_REGIME=PRESUMIDO go run cmd/main.go
```

**Lucro Real:**
```bash
TAX_REGIME=REAL go run cmd/main.go
```

## Exemplo de Saída

```
═══════════════════════════════════════════════════════
  Sistema de Cálculo de Impostos
═══════════════════════════════════════════════════════

Regime Tributário: Simples Nacional
Receita: R$ 10000.00
Imposto Calculado: R$ 600.00

═══════════════════════════════════════════════════════
```

## Benefícios do DIP neste Projeto

✅ **Flexibilidade**: Troque a implementação via variável de ambiente sem modificar código
✅ **Testabilidade**: Fácil criar mocks da interface `Calculator` para testes
✅ **Manutenibilidade**: Adicione novos regimes sem alterar código existente
✅ **Desacoplamento**: O `main.go` não conhece as implementações concretas
✅ **Open/Closed Principle**: Aberto para extensão, fechado para modificação

## Adicionando um Novo Regime Tributário

1. Crie um novo arquivo em `internal/calculator/` implementando a interface `Calculator`
2. Adicione um novo case no switch da factory
3. Pronto! Sem necessidade de alterar o código principal

## Conceitos Aprendidos

- **Interface Segregation**: Interface pequena e focada
- **Dependency Injection**: Via factory pattern
- **Programação para Interface**: O código usa `tax.Calculator`, não os tipos concretos
- **Factory Pattern**: Encapsula a lógica de criação de objetos

---

**Princípio fundamental**: Dependa de abstrações (interfaces), não de concretizações (structs).
