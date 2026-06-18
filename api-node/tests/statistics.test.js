const { computeStatistics, isDiagonal } = require('../src/statistics');

describe('isDiagonal', () => {
  test('matriz diagonal verdadera', () => {
    expect(isDiagonal([[1, 0], [0, 2]])).toBe(true);
  });

  test('matriz no diagonal', () => {
    expect(isDiagonal([[1, 2], [0, 2]])).toBe(false);
  });

  test('matriz no cuadrada no es diagonal', () => {
    expect(isDiagonal([[1, 0, 0], [0, 2, 0]])).toBe(false);
  });

  test('identidad es diagonal', () => {
    expect(isDiagonal([[1, 0, 0], [0, 1, 0], [0, 0, 1]])).toBe(true);
  });

  test('tolerancia de punto flotante', () => {
    expect(isDiagonal([[5, 1e-12], [1e-12, 7]])).toBe(true);
  });
});

describe('computeStatistics', () => {
  test('calcula max, min, promedio y suma', () => {
    const matrices = [{ name: 'a', data: [[1, 2, 3], [4, 5, 6]] }];
    const stats = computeStatistics(matrices);
    expect(stats.max).toBe(6);
    expect(stats.min).toBe(1);
    expect(stats.sum).toBe(21);
    expect(stats.count).toBe(6);
    expect(stats.average).toBeCloseTo(3.5);
  });

  test('agrega valores de varias matrices', () => {
    const matrices = [
      { name: 'a', data: [[1, 2]] },
      { name: 'b', data: [[-5, 10]] },
    ];
    const stats = computeStatistics(matrices);
    expect(stats.max).toBe(10);
    expect(stats.min).toBe(-5);
    expect(stats.sum).toBe(8);
    expect(stats.count).toBe(4);
  });

  test('detecta si alguna matriz es diagonal', () => {
    const matrices = [
      { name: 'rotated', data: [[1, 2], [3, 4]] },
      { name: 'diag', data: [[9, 0], [0, 3]] },
    ];
    const stats = computeStatistics(matrices);
    expect(stats.diagonal.anyDiagonal).toBe(true);
    expect(stats.diagonal.perMatrix).toEqual([
      { name: 'rotated', isDiagonal: false },
      { name: 'diag', isDiagonal: true },
    ]);
  });

  test('maneja números negativos y decimales', () => {
    const stats = computeStatistics([{ name: 'a', data: [[-1.5, 2.5], [0, -3]] }]);
    expect(stats.min).toBe(-3);
    expect(stats.max).toBe(2.5);
    expect(stats.sum).toBeCloseTo(-2);
  });

  test('lanza error con entrada vacía', () => {
    expect(() => computeStatistics([])).toThrow();
  });

  test('lanza error con valores no numéricos', () => {
    expect(() => computeStatistics([{ name: 'a', data: [[1, 'x']] }])).toThrow();
  });
});
