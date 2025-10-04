package calculator

import "github.com/matheus-biesek/golang-dependency-injection/tax"

// LucroPresumido implementa o cálculo de impostos pelo regime Lucro Presumido
type LucroPresumido struct{}

// NewLucroPresumido cria uma nova instância de LucroPresumido
func NewLucroPresumido() tax.Calculator {
	return &LucroPresumido{}
}

// Calculate calcula o imposto no regime Lucro Presumido (alíquota de 11.33%)
func (l *LucroPresumido) Calculate(revenue float64) float64 {
	return revenue * 0.1133
}

// GetName retorna o nome do regime tributário em português
func (l *LucroPresumido) GetName() string {
	return "Lucro Presumido"
}
