package decomposer

import (
	"math"
	"testing"

	"github.com/interseguro/qr-api/internal/domain"
)

func TestDecompose_ReconstructsOriginalMatrix(t *testing.T) {
	a := domain.Matrix{
		{12, -51, 4},
		{6, 167, -68},
		{-4, 24, -41},
	}

	g := NewGramSchmidtDecomposer()
	result, err := g.Decompose(a)
	if err != nil {
		t.Fatalf("no se esperaba error, se obtuvo: %v", err)
	}

	// Verificamos que Q * R reconstruya A (dentro de una tolerancia).
	reconstructed := multiply(result.Q, result.R)
	for i := range a {
		for j := range a[i] {
			if math.Abs(reconstructed[i][j]-a[i][j]) > 1e-3 {
				t.Errorf("Q*R[%d][%d] = %v, se esperaba %v", i, j, reconstructed[i][j], a[i][j])
			}
		}
	}
}

func TestDecompose_RectangularMatrix(t *testing.T) {
	a := domain.Matrix{
		{1, 2},
		{3, 4},
		{5, 6},
	}
	g := NewGramSchmidtDecomposer()
	result, err := g.Decompose(a)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if result.Q.Rows() != 3 || result.Q.Cols() != 2 {
		t.Errorf("dimensiones de Q incorrectas: %dx%d", result.Q.Rows(), result.Q.Cols())
	}
	if result.R.Rows() != 2 || result.R.Cols() != 2 {
		t.Errorf("dimensiones de R incorrectas: %dx%d", result.R.Rows(), result.R.Cols())
	}
}

func multiply(a, b domain.Matrix) domain.Matrix {
	rows, inner, cols := a.Rows(), b.Rows(), b.Cols()
	result := make(domain.Matrix, rows)
	for i := 0; i < rows; i++ {
		result[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			sum := 0.0
			for k := 0; k < inner; k++ {
				sum += a[i][k] * b[k][j]
			}
			result[i][j] = sum
		}
	}
	return result
}
