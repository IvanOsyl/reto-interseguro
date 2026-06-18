package matrix

import (
	"math"
	"testing"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   [][]float64
		wantErr bool
	}{
		{"válida rectangular", [][]float64{{1, 2, 3}, {4, 5, 6}}, false},
		{"vacía", [][]float64{}, true},
		{"filas vacías", [][]float64{{}}, true},
		{"no rectangular", [][]float64{{1, 2}, {3}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestRotate90(t *testing.T) {
	a := [][]float64{
		{1, 2, 3},
		{4, 5, 6},
	}
	want := [][]float64{
		{4, 1},
		{5, 2},
		{6, 3},
	}
	got := Rotate90(a)
	if !equal(got, want) {
		t.Fatalf("Rotate90() = %v, want %v", got, want)
	}
}

func TestRotate90Square(t *testing.T) {
	a := [][]float64{
		{1, 2},
		{3, 4},
	}
	want := [][]float64{
		{3, 1},
		{4, 2},
	}
	if got := Rotate90(a); !equal(got, want) {
		t.Fatalf("Rotate90() = %v, want %v", got, want)
	}
}

// TestQRReconstructsA verifica el invariante fundamental A = Q·R.
func TestQRReconstructsA(t *testing.T) {
	inputs := [][][]float64{
		{{12, -51, 4}, {6, 167, -68}, {-4, 24, -41}},
		{{1, 2}, {3, 4}, {5, 6}},
		{{2, 0}, {0, 3}},
	}
	for idx, a := range inputs {
		q, r := QR(a)
		reconstructed := Multiply(q, r)
		if !approxEqual(reconstructed, a, 1e-6) {
			t.Fatalf("caso %d: Q·R no reconstruye A.\nQ·R = %v\nA = %v", idx, reconstructed, a)
		}
	}
}

// TestQROrthonormalColumns verifica que las columnas de Q sean ortonormales.
func TestQROrthonormalColumns(t *testing.T) {
	a := [][]float64{{12, -51, 4}, {6, 167, -68}, {-4, 24, -41}}
	q, _ := QR(a)
	n := len(q[0])
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			var dot float64
			for k := 0; k < len(q); k++ {
				dot += q[k][i] * q[k][j]
			}
			expected := 0.0
			if i == j {
				expected = 1.0
			}
			if math.Abs(dot-expected) > 1e-6 {
				t.Fatalf("columnas %d,%d: producto interno = %f, esperado %f", i, j, dot, expected)
			}
		}
	}
}

// TestQRUpperTriangular verifica que R sea triangular superior.
func TestQRUpperTriangular(t *testing.T) {
	a := [][]float64{{12, -51, 4}, {6, 167, -68}, {-4, 24, -41}}
	_, r := QR(a)
	for i := 0; i < len(r); i++ {
		for j := 0; j < i; j++ {
			if math.Abs(r[i][j]) > 1e-9 {
				t.Fatalf("R[%d][%d] = %f, esperado 0 (debe ser triangular superior)", i, j, r[i][j])
			}
		}
	}
}

func equal(a, b [][]float64) bool {
	return approxEqual(a, b, 0)
}

func approxEqual(a, b [][]float64, tol float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if math.Abs(a[i][j]-b[i][j]) > tol {
				return false
			}
		}
	}
	return true
}
