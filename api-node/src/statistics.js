// Cálculo de estadísticas sobre un conjunto de matrices.

const EPSILON = 1e-9;

/**
 * Indica si una matriz es diagonal: debe ser cuadrada y tener todos los
 * elementos fuera de la diagonal principal iguales a 0 (tolerancia EPSILON).
 * @param {number[][]} matrix
 * @returns {boolean}
 */
function isDiagonal(matrix) {
  if (!Array.isArray(matrix) || matrix.length === 0) return false;
  const n = matrix.length;
  for (const row of matrix) {
    if (!Array.isArray(row) || row.length !== n) return false; // no cuadrada
  }
  for (let i = 0; i < n; i++) {
    for (let j = 0; j < n; j++) {
      if (i !== j && Math.abs(matrix[i][j]) > EPSILON) {
        return false;
      }
    }
  }
  return true;
}

/**
 * Calcula max, min, promedio, suma total (en una sola pasada O(N)) y la
 * verificación de matriz diagonal por cada matriz del conjunto.
 * @param {{name: string, data: number[][]}[]} matrices
 */
function computeStatistics(matrices) {
  if (!Array.isArray(matrices) || matrices.length === 0) {
    throw new Error('se requiere un array no vacío de matrices');
  }

  let max = -Infinity;
  let min = Infinity;
  let sum = 0;
  let count = 0;
  const perMatrix = [];

  for (const entry of matrices) {
    if (!entry || !Array.isArray(entry.data)) {
      throw new Error('cada matriz debe tener la forma { name, data: number[][] }');
    }
    for (const row of entry.data) {
      if (!Array.isArray(row)) {
        throw new Error('cada matriz debe ser un array de arrays de números');
      }
      for (const value of row) {
        if (typeof value !== 'number' || Number.isNaN(value)) {
          throw new Error('todos los elementos deben ser números');
        }
        if (value > max) max = value;
        if (value < min) min = value;
        sum += value;
        count += 1;
      }
    }
    perMatrix.push({ name: entry.name, isDiagonal: isDiagonal(entry.data) });
  }

  if (count === 0) {
    throw new Error('las matrices no contienen valores');
  }

  return {
    max,
    min,
    average: sum / count,
    sum,
    count,
    diagonal: {
      anyDiagonal: perMatrix.some((m) => m.isDiagonal),
      perMatrix,
    },
  };
}

module.exports = { computeStatistics, isDiagonal };
