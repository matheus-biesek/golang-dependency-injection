package main

import (
	"fmt"
	"log"

	"github.com/matheus-biesek/golang-dependency-injection/internal/factory"
)

func main() {
	// Obtém o calculador de impostos através da factory
	// A implementação concreta é definida pela variável de ambiente TAX_REGIME
	calculator, err := factory.NewTaxCalculator()
	if err != nil {
		log.Fatalf("Erro ao criar calculador de impostos: %v", err)
	}

	// O código trabalha apenas com a interface, não com implementações concretas
	// Isso é DIP em ação: dependemos de abstrações, não de concretizações
	revenue := 10000.0

	fmt.Printf("═══════════════════════════════════════════════════════\n")
	fmt.Printf("  Sistema de Cálculo de Impostos\n")
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")
	fmt.Printf("Regime Tributário: %s\n", calculator.GetName())
	fmt.Printf("Receita: R$ %.2f\n", revenue)
	fmt.Printf("Imposto Calculado: R$ %.2f\n", calculator.Calculate(revenue))
	fmt.Printf("\n═══════════════════════════════════════════════════════\n")
}
