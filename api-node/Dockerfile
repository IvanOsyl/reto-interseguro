FROM node:20-alpine
WORKDIR /app

# Instala solo dependencias de producción.
COPY package.json ./
RUN npm install --omit=dev

COPY src ./src

EXPOSE 4000
HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -qO- http://localhost:4000/health || exit 1

CMD ["node", "src/server.js"]
