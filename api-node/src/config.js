// Configuración de la Stats API desde variables de entorno.
module.exports = {
  port: process.env.PORT || 4000,
  // Debe coincidir con el JWT_SECRET de la Matrix API (Go).
  jwtSecret: process.env.JWT_SECRET || 'super-secret-shared-key-change-me',
};
