const request = require('supertest');
const jwt = require('jsonwebtoken');
const { createApp } = require('../src/app');
const { jwtSecret } = require('../src/config');

const app = createApp();

function token(sub = 'go-service') {
  return jwt.sign({ sub }, jwtSecret, { algorithm: 'HS256', expiresIn: '1h' });
}

describe('GET /health', () => {
  test('responde 200 sin auth', async () => {
    const res = await request(app).get('/health');
    expect(res.status).toBe(200);
    expect(res.body.status).toBe('ok');
  });
});

describe('POST /api/v1/statistics', () => {
  const payload = {
    matrices: [
      { name: 'original', data: [[1, 2], [3, 4]] },
      { name: 'diag', data: [[5, 0], [0, 9]] },
    ],
  };

  test('rechaza peticiones sin token (401)', async () => {
    const res = await request(app).post('/api/v1/statistics').send(payload);
    expect(res.status).toBe(401);
  });

  test('rechaza tokens inválidos (401)', async () => {
    const res = await request(app)
      .post('/api/v1/statistics')
      .set('Authorization', 'Bearer token-falso')
      .send(payload);
    expect(res.status).toBe(401);
  });

  test('calcula estadísticas con token válido (200)', async () => {
    const res = await request(app)
      .post('/api/v1/statistics')
      .set('Authorization', `Bearer ${token()}`)
      .send(payload);

    expect(res.status).toBe(200);
    expect(res.body.statistics.max).toBe(9);
    expect(res.body.statistics.min).toBe(0);
    expect(res.body.statistics.sum).toBe(24);
    expect(res.body.statistics.diagonal.anyDiagonal).toBe(true);
  });

  test('devuelve 400 con payload inválido', async () => {
    const res = await request(app)
      .post('/api/v1/statistics')
      .set('Authorization', `Bearer ${token()}`)
      .send({ matrices: 'no-es-array' });
    expect(res.status).toBe(400);
  });
});
