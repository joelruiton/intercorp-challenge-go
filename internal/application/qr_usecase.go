package application

import (
	"fmt"

	"github.com/interseguro/qr-api/internal/domain"
)

// Agrupa la factorización QR y las estadísticas obtenidas desde la API en Node
type QRUseCaseResult struct {
	QR    domain.QRResult      `json:"qr"`
	Stats domain.StatsResponse `json:"stats"`
}

// Validar entrada, factorizar y delegar el cálculo de estadísticas a la API en Node.js.
type QRUseCase struct {
	decomposer domain.Decomposer
	publisher  domain.StatsPublisher
}

// Construye el caso de uso inyectando sus dependencias.
func NewQRUseCase(decomposer domain.Decomposer, publisher domain.StatsPublisher) *QRUseCase {
	return &QRUseCase{decomposer: decomposer, publisher: publisher}
}

// Valida la matriz de entrada, calcula su factorización QR y solicita a la API en Node
func (uc *QRUseCase) Execute(m domain.Matrix, authToken string) (QRUseCaseResult, error) {
	if err := m.Validate(); err != nil {
		return QRUseCaseResult{}, fmt.Errorf("matriz inválida: %w", err)
	}
	if m.Rows() < m.Cols() {
		return QRUseCaseResult{}, fmt.Errorf(
			"la factorización QR requiere filas >= columnas (recibido %dx%d)", m.Rows(), m.Cols())
	}

	qr, err := uc.decomposer.Decompose(m)
	if err != nil {
		return QRUseCaseResult{}, fmt.Errorf("error al factorizar la matriz: %w", err)
	}

	stats, err := uc.publisher.PublishAndGetStats(map[string]domain.Matrix{
		"Q": qr.Q,
		"R": qr.R,
	}, authToken)
	if err != nil {
		return QRUseCaseResult{}, fmt.Errorf("error al comunicarse con la API de estadísticas: %w", err)
	}

	return QRUseCaseResult{QR: qr, Stats: stats}, nil
}
