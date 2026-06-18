// Package matrix implementa las operaciones algebraicas sobre matrices:
// validación, rotación 90° y factorización QR (Gram-Schmidt modificado).
package matrix

import (
	"errors"
	"math"
)

// epsilon es la tolerancia usada para comparaciones de punto flotante.
const epsilon = 1e-9

// Validate verifica que la matriz sea no vacía y rectangular.
func Validate(m [][]float64) error {
	if len(m) == 0 {
		return errors.New("la matriz no puede estar vacía")
	}
	cols := len(m[0])
	if cols == 0 {
		return errors.New("las filas de la matriz no pueden estar vacías")
	}
	for _, row := range m {
		if len(row) != cols {
			return errors.New("la matriz debe ser rectangular (todas las filas con igual longitud)")
		}
	}
	return nil
}

// Rotate90 rota la matriz 90° en sentido horario.
// Para A de m×n devuelve R de n×m con R[i][j] = A[m-1-j][i].
func Rotate90(a [][]float64) [][]float64 {
	m := len(a)
	n := len(a[0])
	r := make([][]float64, n)
	for i := 0; i < n; i++ {
		r[i] = make([]float64, m)
		for j := 0; j < m; j++ {
			r[i][j] = a[m-1-j][i]
		}
	}
	return r
}

// QR calcula la factorización QR de A (A = Q·R) usando Gram-Schmidt modificado.
// Para A de m×n devuelve Q de m×n (columnas ortonormales) y R de n×n (triangular
// superior). Columnas linealmente dependientes producen una columna nula en Q.
func QR(a [][]float64) (q [][]float64, r [][]float64) {
	m := len(a)
	n := len(a[0])

	// v contiene las columnas de A como vectores; trabajamos por columnas.
	v := make([][]float64, n)
	for j := 0; j < n; j++ {
		v[j] = make([]float64, m)
		for i := 0; i < m; i++ {
			v[j][i] = a[i][j]
		}
	}

	qCols := make([][]float64, n) // columnas ortonormales (vectores de longitud m)
	r = make([][]float64, n)
	for i := range r {
		r[i] = make([]float64, n)
	}

	for i := 0; i < n; i++ {
		norm := vectorNorm(v[i])
		r[i][i] = norm

		qCols[i] = make([]float64, m)
		if norm > epsilon {
			for k := 0; k < m; k++ {
				qCols[i][k] = v[i][k] / norm
			}
		}
		// Resta de la componente de las columnas restantes (Gram-Schmidt modificado).
		for j := i + 1; j < n; j++ {
			dot := dotProduct(qCols[i], v[j])
			r[i][j] = dot
			for k := 0; k < m; k++ {
				v[j][k] -= dot * qCols[i][k]
			}
		}
	}

	// Convierte las columnas de Q a la representación fila×columna (m×n).
	q = make([][]float64, m)
	for i := 0; i < m; i++ {
		q[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			q[i][j] = qCols[j][i]
		}
	}
	return q, r
}

// Multiply realiza el producto matricial A·B (usado en pruebas para verificar QR).
func Multiply(a, b [][]float64) [][]float64 {
	rowsA, colsA := len(a), len(a[0])
	colsB := len(b[0])
	out := make([][]float64, rowsA)
	for i := 0; i < rowsA; i++ {
		out[i] = make([]float64, colsB)
		for j := 0; j < colsB; j++ {
			var sum float64
			for k := 0; k < colsA; k++ {
				sum += a[i][k] * b[k][j]
			}
			out[i][j] = sum
		}
	}
	return out
}

func vectorNorm(v []float64) float64 {
	var sum float64
	for _, x := range v {
		sum += x * x
	}
	return math.Sqrt(sum)
}

func dotProduct(a, b []float64) float64 {
	var sum float64
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}
