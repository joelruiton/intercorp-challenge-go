package domain

import "errors"

// Matrix representa una matriz rectangular de números reales
type Matrix [][]float64

// Rows retorna el número de filas.
func (m Matrix) Rows() int { return len(m) }

// Cols retorna el número de columnas (0 si la matriz está vacía)
func (m Matrix) Cols() int {
	if len(m) == 0 {
		return 0
	}
	return len(m[0])
}

// Verifica que la matriz sea rectangular (todas las filas con igual número de columnas) y no esté vacía
func (m Matrix) Validate() error {
	if len(m) == 0 {
		return errors.New("la matriz no puede estar vacía")
	}
	cols := len(m[0])
	if cols == 0 {
		return errors.New("la matriz no puede tener filas vacías")
	}
	for i, row := range m {
		if len(row) != cols {
			return errors.New("la matriz debe ser rectangular: todas las filas deben tener la misma cantidad de columnas (fila " +
				itoa(i) + " no coincide)")
		}
	}
	return nil
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// QRResult contiene el resultado de la factorización QR: A = Q * R
type QRResult struct {
	Q Matrix `json:"q"`
	R Matrix `json:"r"`
}

// Puerto que define el algoritmo de factorización QR
type Decomposer interface {
	Decompose(m Matrix) (QRResult, error)
}

// DTO de dominio con las estadísticas calculadas por la API en Node.js sobre las matrices Q y R
type StatsResponse struct {
	Max            float64         `json:"max"`
	Min            float64         `json:"min"`
	Average        float64         `json:"average"`
	Sum            float64         `json:"sum"`
	DiagonalChecks []DiagonalCheck `json:"diagonalChecks"`
}

// Indica si una matriz específica es diagonal
type DiagonalCheck struct {
	Matrix     string `json:"matrix"`
	IsDiagonal bool   `json:"isDiagonal"`
}

// Puerto de salida hacia la API en Node.js
type StatsPublisher interface {
	PublishAndGetStats(matrices map[string]Matrix, authToken string) (StatsResponse, error)
}
