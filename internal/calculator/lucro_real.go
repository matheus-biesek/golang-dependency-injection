package calculator

import "github.com/matheus-biesek/golang-dependency-injection/tax"

// LucroReal implementa o cálculo de impostos pelo regime Lucro Real
type LucroReal struct{}

// NewLucroReal cria uma nova instância de LucroReal
func NewLucroReal() tax.Calculator {
	return &LucroReal{}
}

// Calculate calcula o imposto no regime Lucro Real (alíquota de 15%)
func (l *LucroReal) Calculate(revenue float64) float64 {
	return revenue * 0.15
}

// GetName retorna o nome do regime tributário em português
func (l *LucroReal) GetName() string {
	return "Lucro Real"
}
