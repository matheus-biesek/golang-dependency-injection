package tax

// Calculator define a interface para cálculo de impostos
// Esta é a ABSTRAÇÃO que tanto módulos de alto nível quanto baixo nível dependem
type Calculator interface {
	Calculate(revenue float64) float64
	GetName() string
}
