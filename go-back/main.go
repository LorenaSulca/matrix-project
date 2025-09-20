// Package main implementa una API RESTful para factorización QR de matrices.
// La API recibe matrices rectangulares y devuelve su descomposición QR utilizando
// el algoritmo de Gram-Schmidt modificado.

package main

import (
	"fmt"
	"math"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type MatrixRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

type MatrixResponse struct {
	Q     [][]float64 `json:"q"`
	R     [][]float64 `json:"r"`
	Error string      `json:"error"`
}

func qrFactorization(matrix [][]float64) ([][]float64, [][]float64, error) {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return nil, nil, fmt.Errorf("matriz vacía")
	}

	m := len(matrix)    // filas
	n := len(matrix[0]) // columnas

	// Verificar que la matriz sea rectangular
	for i := 0; i < m; i++ {
		if len(matrix[i]) != n {
			return nil, nil, fmt.Errorf("la matriz debe ser rectangular")
		}
	}

	// Inicializar Q y R
	Q := make([][]float64, m)
	for i := range Q {
		Q[i] = make([]float64, n)
	}

	R := make([][]float64, n)
	for i := range R {
		R[i] = make([]float64, n)
	}

	// Algoritmo de Gram-Schmidt modificado
	for j := 0; j < n; j++ {
		// Copiar la columna j de la matriz original
		col := make([]float64, m)
		for i := 0; i < m; i++ {
			col[i] = matrix[i][j]
		}

		// Ortogonalización de Gram-Schmidt
		for k := 0; k < j; k++ {
			// Calcular R[k][j] = Q[:,k]^T * A[:,j]
			dot := 0.0
			for i := 0; i < m; i++ {
				dot += Q[i][k] * matrix[i][j]
			}
			R[k][j] = dot

			// col = col - R[k][j] * Q[:,k]
			for i := 0; i < m; i++ {
				col[i] -= R[k][j] * Q[i][k]
			}
		}

		// Calcular la norma de col
		norm := 0.0
		for i := 0; i < m; i++ {
			norm += col[i] * col[i]
		}
		norm = math.Sqrt(norm)

		if norm < 1e-12 {
			return nil, nil, fmt.Errorf("matriz linealmente dependiente")
		}

		R[j][j] = norm

		// Normalizar para obtener Q[:,j]
		for i := 0; i < m; i++ {
			Q[i][j] = col[i] / norm
		}
	}

	return Q, R, nil
}

func mustGetenv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("missing required environment variable: %s", key))
	}
	return val
}

func main() {
	_ = godotenv.Load()
	frontendURL := mustGetenv("FRONTEND_URL")
	port := mustGetenv("PORT")
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{frontendURL},
		AllowMethods:     []string{"POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	router.POST("/rotate", func(c *gin.Context) {
		var req MatrixRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		q, r, err := qrFactorization(req.Matrix)

		var errorMsg string
		if err != nil {
			errorMsg = err.Error()
		}

		c.JSON(http.StatusOK, MatrixResponse{q, r, errorMsg})
	})

	router.Run(":" + port)
}
