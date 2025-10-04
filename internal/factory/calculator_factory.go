package factory

import (
	"fmt"
	"os"
	"strings"

	"github.com/matheus-biesek/golang-dependency-injection/internal/calculator"
	"github.com/matheus-biesek/golang-dependency-injection/tax"
)

// NewTaxCalculator cria uma instância de Calculator baseado na variável de ambiente TAX_REGIME
// Este é o ponto onde a injeção de dependência acontece
func NewTaxCalculator() (tax.Calculator, error) {
	regime := strings.ToUpper(os.Getenv("TAX_REGIME"))

	switch regime {
	case "SIMPLES":
		return calculator.NewSimplesNacional(), nil
	case "PRESUMIDO":
		return calculator.NewLucroPresumido(), nil
	case "REAL":
		return calculator.NewLucroReal(), nil
	case "":
		return nil, fmt.Errorf("variável de ambiente TAX_REGIME não está definida")
	default:
		return nil, fmt.Errorf("regime tributário inválido: %s (valores válidos: SIMPLES, PRESUMIDO, REAL)", regime)
	}
}
