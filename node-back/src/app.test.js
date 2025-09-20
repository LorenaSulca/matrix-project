// app.test.js
const { isDiagonal, getMatrixData } = require('./app');

describe('isDiagonal function', () => {
  test('should return true for diagonal 2x2 matrix', () => {
    const matrix = [
      [1, 0],
      [0, 1]
    ];
    expect(isDiagonal(matrix)).toBe(true);
  });

  test('should return true for diagonal 3x3 matrix', () => {
    const matrix = [
      [5, 0, 0],
      [0, 3, 0],
      [0, 0, 7]
    ];
    expect(isDiagonal(matrix)).toBe(true);
  });

  test('should return false for non-diagonal matrix', () => {
    const matrix = [
      [1, 2],
      [3, 4]
    ];
    expect(isDiagonal(matrix)).toBe(false);
  });

  test('should return false for rectangular matrix', () => {
    const matrix = [
      [1, 0, 0],
      [0, 1, 0]
    ];
    expect(isDiagonal(matrix)).toBe(false);
  });

  test('should return true for diagonal matrix with zeros', () => {
    const matrix = [
      [0, 0],
      [0, 0]
    ];
    expect(isDiagonal(matrix)).toBe(true);
  });
});

describe('getMatrixData function', () => {
  test('should calculate correct statistics for 2x2 matrix', () => {
    const matrix = [
      [1, 2],
      [3, 4]
    ];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(4);
    expect(result.min).toBe(1);
    expect(result.sum).toBe(10);
    expect(result.avr).toBe(2.5);
    expect(result.isDiagonal).toBe(false);
  });

  test('should calculate correct statistics for diagonal matrix', () => {
    const matrix = [
      [5, 0],
      [0, 3]
    ];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(5);
    expect(result.min).toBe(0);
    expect(result.sum).toBe(8);
    expect(result.avr).toBe(2);
    expect(result.isDiagonal).toBe(true);
  });

  test('should calculate correct statistics for 3x3 matrix', () => {
    const matrix = [
      [1, 2, 3],
      [4, 5, 6],
      [7, 8, 9]
    ];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(9);
    expect(result.min).toBe(1);
    expect(result.sum).toBe(45);
    expect(result.avr).toBe(5);
    expect(result.isDiagonal).toBe(false);
  });

  test('should handle negative numbers', () => {
    const matrix = [
      [-1, -2],
      [-3, -4]
    ];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(-1);
    expect(result.min).toBe(-4);
    expect(result.sum).toBe(-10);
    expect(result.avr).toBe(-2.5);
    expect(result.isDiagonal).toBe(false);
  });

  test('should handle 1x1 matrix', () => {
    const matrix = [[42]];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(42);
    expect(result.min).toBe(42);
    expect(result.sum).toBe(42);
    expect(result.avr).toBe(42);
    expect(result.isDiagonal).toBe(true);
  });

  test('should handle rectangular matrix', () => {
    const matrix = [
      [1, 2, 3],
      [4, 5, 6]
    ];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(6);
    expect(result.min).toBe(1);
    expect(result.sum).toBe(21);
    expect(result.avr).toBe(3.5);
    expect(result.isDiagonal).toBe(false);
  });

  test('should handle decimal numbers', () => {
    const matrix = [
      [1.5, 2.5],
      [3.5, 4.5]
    ];
    const result = getMatrixData(matrix);
    
    expect(result.max).toBe(4.5);
    expect(result.min).toBe(1.5);
    expect(result.sum).toBe(12);
    expect(result.avr).toBe(3);
    expect(result.isDiagonal).toBe(false);
  });
});