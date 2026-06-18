// Middleware de autenticación JWT (HS256) para la Stats API.
const jwt = require('jsonwebtoken');
const { jwtSecret } = require('./config');

/**
 * Exige un header `Authorization: Bearer <jwt>` válido firmado con jwtSecret.
 */
function authMiddleware(req, res, next) {
  const header = req.headers.authorization || '';
  if (!header.startsWith('Bearer ')) {
    return res.status(401).json({ error: 'falta el header Authorization Bearer' });
  }
  const token = header.slice('Bearer '.length);
  try {
    const payload = jwt.verify(token, jwtSecret, { algorithms: ['HS256'] });
    req.user = payload;
    return next();
  } catch (err) {
    return res.status(401).json({ error: 'token inválido o expirado' });
  }
}

module.exports = { authMiddleware };
