package newton

import (
	"errors"
	"math"
)

// SolvableFunction - інтерфейс для функції, корінь якої можна знайти.
// Він вимагає реалізації самої функції F(x) та її похідної Fp(x).
type SolvableFunction interface {
	F(x float64) float64
	Fp(x float64) float64 // F'(x)
}

// NewtonMethod знаходить корінь рівняння, представленого інтерфейсом SolvableFunction.
// Функція передається як параметр `f`, який є вказівником на структуру, що реалізує інтерфейс.
func NewtonMethod(f SolvableFunction, x0, epsilon float64, maxIterations int) (float64, int, error) {
	x := x0
	for i := 0; i < maxIterations; i++ {
		fx := f.F(x)
		fpx := f.Fp(x)

		if math.Abs(fpx) < 1e-12 {
			return 0, i, errors.New("похідна занадто близька до нуля")
		}

		xNext := x - fx/fpx
		if math.Abs(xNext-x) < epsilon {
			return xNext, i + 1, nil
		}
		x = xNext
	}
	return x, maxIterations, errors.New("перевищено ліміт ітерацій")
}

// LogEquation - конкретна реалізація рівняння 3x - 4ln(x) - 5 = 0.
type LogEquation struct{}

// F реалізує метод інтерфейсу для 3x - 4ln(x) - 5.
func (eq *LogEquation) F(x float64) float64 {
	return 3*x - 4*math.Log(x) - 5
}

// Fp реалізує метод інтерфейсу для похідної (3 - 4/x).
func (eq *LogEquation) Fp(x float64) float64 {
	return 3 - (4 / x)
}
