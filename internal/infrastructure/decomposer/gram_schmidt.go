package decomposer

import (
	"math"

	"github.com/interseguro/qr-api/internal/domain"
)

// Implementa domain.Decomposer usando el método de Gram-Schmidt modificado,
// válido para matrices rectangulares A (m x n) con m >= n y columnas linealmente independientes.
type GramSchmidtDecomposer struct{}

// Crea una nueva instancia del decompositor.
func NewGramSchmidtDecomposer() *GramSchmidtDecomposer {
	return &GramSchmidtDecomposer{}
}

// Decompose calcula A = Q * R donde Q tiene columnas ortonormales (m x n) y R es triangular superior (n x n).
func (g *GramSchmidtDecomposer) Decompose(a domain.Matrix) (domain.QRResult, error) {
	m, n := a.Rows(), a.Cols()

	// Copiamos las columnas de A como vectores independientes.
	v := make([][]float64, n)
	for j := 0; j < n; j++ {
		v[j] = make([]float64, m)
		for i := 0; i < m; i++ {
			v[j][i] = a[i][j]
		}
	}

	q := make([][]float64, n)
	r := make([][]float64, n)
	for j := 0; j < n; j++ {
		r[j] = make([]float64, n)
	}

	for j := 0; j < n; j++ {
		norm := euclideanNorm(v[j])
		r[j][j] = norm
		if norm < 1e-12 {
			// Columna linealmente dependiente: R queda con 0 en la diagonal.
			q[j] = make([]float64, m)
		} else {
			q[j] = scale(v[j], 1/norm)
		}

		for k := j + 1; k < n; k++ {
			proj := dot(q[j], v[k])
			r[j][k] = proj
			v[k] = subtract(v[k], scale(q[j], proj))
		}
	}

	return domain.QRResult{
		Q: columnsToMatrix(q, m, n),
		R: rowsToMatrix(r),
	}, nil
}

// Convierte una lista de filas ya construidas (r[j][k] = R[j][k]) en una domain.Matrix, redondeando el ruido de punto flotante.
func rowsToMatrix(rows [][]float64) domain.Matrix {
	result := make(domain.Matrix, len(rows))
	for i, row := range rows {
		result[i] = make([]float64, len(row))
		for j, v := range row {
			result[i][j] = round(v)
		}
	}
	return result
}

func euclideanNorm(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += x * x
	}
	return math.Sqrt(sum)
}

func dot(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func scale(v []float64, s float64) []float64 {
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = x * s
	}
	return out
}

func subtract(a, b []float64) []float64 {
	out := make([]float64, len(a))
	for i := range a {
		out[i] = a[i] - b[i]
	}
	return out
}

// Transpone una lista de columnas (cada una de tamaño rows) a una domain.Matrix de rows x cols.
func columnsToMatrix(cols [][]float64, rows, numCols int) domain.Matrix {
	result := make(domain.Matrix, rows)
	for i := 0; i < rows; i++ {
		result[i] = make([]float64, numCols)
		for j := 0; j < numCols; j++ {
			result[i][j] = round(cols[j][i])
		}
	}
	return result
}

// Redondea a 6 decimales para evitar ruido de punto flotante en la respuesta JSON.
func round(x float64) float64 {
	const factor = 1e6
	return math.Round(x*factor) / factor
}
