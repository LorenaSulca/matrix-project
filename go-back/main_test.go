package main

import (
	"testing"
)

func TestQRFactorization_ValidMatrix(t *testing.T) {
	matrix := [][]float64{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	Q, R, err := qrFactorization(matrix)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if Q == nil {
		t.Error("Q should not be nil")
	}

	if R == nil {
		t.Error("R should not be nil")
	}

	// Verificar dimensiones
	if len(Q) != 3 {
		t.Errorf("Q should have 3 rows, got %d", len(Q))
	}

	if len(Q[0]) != 2 {
		t.Errorf("Q should have 2 columns, got %d", len(Q[0]))
	}

	if len(R) != 2 {
		t.Errorf("R should have 2 rows, got %d", len(R))
	}

	if len(R[0]) != 2 {
		t.Errorf("R should have 2 columns, got %d", len(R[0]))
	}
}

func TestQRFactorization_EmptyMatrix(t *testing.T) {
	matrix := [][]float64{}

	Q, R, err := qrFactorization(matrix)

	if err == nil {
		t.Error("Expected error for empty matrix")
	}

	if Q != nil {
		t.Error("Q should be nil for empty matrix")
	}

	if R != nil {
		t.Error("R should be nil for empty matrix")
	}
}

func TestQRFactorization_EmptyRows(t *testing.T) {
	matrix := [][]float64{{}}

	Q, R, err := qrFactorization(matrix)

	if err == nil {
		t.Error("Expected error for matrix with empty rows")
	}

	if Q != nil {
		t.Error("Q should be nil")
	}

	if R != nil {
		t.Error("R should be nil")
	}
}

func TestQRFactorization_NonRectangularMatrix(t *testing.T) {
	matrix := [][]float64{
		{1, 2, 3},
		{4, 5}, // Fila con menos columnas
		{7, 8, 9},
	}

	Q, R, err := qrFactorization(matrix)

	if err == nil {
		t.Error("Expected error for non-rectangular matrix")
	}

	if Q != nil {
		t.Error("Q should be nil")
	}

	if R != nil {
		t.Error("R should be nil")
	}
}

func TestQRFactorization_SquareMatrix(t *testing.T) {
	matrix := [][]float64{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 10},
	}

	Q, R, err := qrFactorization(matrix)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if Q == nil {
		t.Error("Q should not be nil")
	}

	if R == nil {
		t.Error("R should not be nil")
	}

	// Verificar que es cuadrada
	if len(Q) != 3 || len(Q[0]) != 3 {
		t.Error("Q should be 3x3")
	}

	if len(R) != 3 || len(R[0]) != 3 {
		t.Error("R should be 3x3")
	}
}

func TestQRFactorization_IdentityMatrix(t *testing.T) {
	matrix := [][]float64{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}

	Q, R, err := qrFactorization(matrix)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if Q == nil {
		t.Error("Q should not be nil")
	}

	if R == nil {
		t.Error("R should not be nil")
	}
}
