// Construcción de la aplicación Express (separada del arranque para poder testearla).
const express = require('express');
const { authMiddleware } = require('./auth');
const { computeStatistics } = require('./statistics');

function createApp() {
  const app = express();
  app.use(express.json({ limit: '5mb' }));

  // Healthcheck público.
  app.get('/health', (req, res) => {
    res.json({ status: 'ok', service: 'stats-api' });
  });

  // Endpoint protegido: recibe las matrices de la Matrix API y calcula estadísticas.
  app.post('/api/v1/statistics', authMiddleware, (req, res) => {
    try {
      const { matrices } = req.body || {};
      const statistics = computeStatistics(matrices);
      return res.json({ statistics });
    } catch (err) {
      return res.status(400).json({ error: err.message });
    }
  });

  return app;
}

module.exports = { createApp };
