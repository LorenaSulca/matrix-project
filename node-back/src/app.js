/**
 * Matrix Statistics API
 * 
 * API RESTful para calcular estadísticas de matrices recibidas desde una API Go.
 * Calcula máximo, mínimo, suma, promedio y verifica si la matriz es diagonal.
 * 
 * @version 1.0.0
 */

require("dotenv").config();
const express = require("express");
const cors = require("cors");
const app = express();
app.use(express.json());

const FRONTEND_URL = process.env.FRONTEND_URL;
const PORT = process.env.PORT;

if (!FRONTEND_URL || !PORT) {
  console.error("ENV error");
  process.exit(1);
}

app.use(
  cors({
    origin: FRONTEND_URL,
    methods: ["POST"],
    allowedHeaders: ["Content-Type"],
  }),
);

function isDiagonal(matrix) {
  const rows = matrix.length;
  const cols = matrix[0].length;
  if (rows !== cols) return false;
  for (let i = 0; i < rows; i++) {
    for (let j = 0; j < cols; j++) {
      if (i !== j && matrix[i][j] !== 0) {
        return false;
      }
    }
  }
  return true;
}

function getMatrixData(matrix) {
  const values = matrix.flat();
  const max = Math.max(...values);
  const min = Math.min(...values);
  const sum = values.reduce((acc, val) => acc + val, 0);
  const avr = sum / values.length;
  const diagonal = isDiagonal(matrix);
  return { max, min, sum, avr, isDiagonal: diagonal };
}

app.post("/data", (req, res) => {
  try {
    const matrix = req.body;
    if (!Array.isArray(matrix) || !Array.isArray(matrix[0])) {
      return res
        .status(400)
        .json({ error: "La matrix debe ser un array de arrays." });
    }
    const data = getMatrixData(matrix);
    res.json(data);
  } catch (err) {
    res.status(500).json({ error: "Error procesando la matrix." });
  }
});

if (require.main === module) {
  app.listen(PORT, () => {
    console.log(`Servidor corriendo en http://localhost:${PORT}`);
  });
}

module.exports = { isDiagonal, getMatrixData, app };