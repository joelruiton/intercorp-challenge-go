package domain

import "testing"

func TestValidate_RejectsRaggedMatrix(t *testing.T) {
	m := Matrix{
		{1, 2, 3},
		{4, 5},
	}
	if err := m.Validate(); err == nil {
		t.Error("se esperaba error para una matriz no rectangular")
	}
}

func TestValidate_RejectsEmptyMatrix(t *testing.T) {
	m := Matrix{}
	if err := m.Validate(); err == nil {
		t.Error("se esperaba error para una matriz vacía")
	}
}

func TestValidate_AcceptsRectangularMatrix(t *testing.T) {
	m := Matrix{
		{1, 2},
		{3, 4},
		{5, 6},
	}
	if err := m.Validate(); err != nil {
		t.Errorf("no se esperaba error: %v", err)
	}
}
