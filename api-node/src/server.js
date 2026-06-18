// Punto de arranque de la Stats API (API 2).
const { createApp } = require('./app');
const { port } = require('./config');

const app = createApp();
app.listen(port, () => {
  // eslint-disable-next-line no-console
  console.log(`Stats API escuchando en :${port}`);
});
