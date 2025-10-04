package calculator

import "github.com/matheus-biesek/golang-dependency-injection/tax"

// SimplesNacional implementa o cálculo de impostos pelo regime Simples Nacional
type SimplesNacional struct{}

// NewSimplesNacional cria uma nova instância de SimplesNacional
func NewSimplesNacional() tax.Calculator {
	return &SimplesNacional{}
}

// Calculate calcula o imposto no regime Simples Nacional (alíquota de 6%)
func (s *SimplesNacional) Calculate(revenue float64) float64 {
	return revenue * 0.06
}

// GetName retorna o nome do regime tributário em português
func (s *SimplesNacional) GetName() string {
	return "Simples Nacional"
}
