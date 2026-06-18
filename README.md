# Reto Técnico Interseguro — Procesamiento de Matrices con dos APIs

Sistema compuesto por **dos APIs RESTful** conectadas por HTTP que reciben una
matriz rectangular, la transforman (**rotación 90°** + **factorización QR**) y
calculan **estadísticas** sobre las matrices resultantes. Construido con
**Spec-Driven Design**, protegido con **JWT**, contenerizado con **Docker** y
con **pruebas unitarias e integración** en ambos servicios.

---

## 📐 Arquitectura

```
                         POST /login (user/pass)  ──►  JWT
   ┌────────┐            POST /api/v1/process (Bearer JWT)
   │ Cliente│ ───────────────────────────────────────────────┐
   └────────┘                                                 ▼
                                       ┌───────────────────────────────────┐
                                       │     API 1 · Matrix API            │
                                       │     Go 1.22 + Fiber v2  (:3000)   │
                                       │                                   │
                                       │  1. Valida JWT                    │
                                       │  2. Rota la matriz 90° (horario)  │
                                       │  3. Factoriza QR  (A = Q·R)       │
                                       │  4. Firma JWT de servicio         │
                                       └───────────────┬───────────────────┘
                                                       │ POST /api/v1/statistics
                                                       │ (Bearer JWT de servicio)
                                                       ▼
                                       ┌───────────────────────────────────┐
                                       │     API 2 · Stats API             │
                                       │     Node.js 20 + Express (:4000)  │
                                       │                                   │
                                       │  max · min · promedio · suma      │
                                       │  verificación de matriz diagonal  │
                                       └───────────────┬───────────────────┘
                                                       │ { statistics }
                                                       ▼
                          Respuesta agregada al cliente:
                          { original, rotated, qr:{Q,R}, statistics }
```

| Componente | Stack | Puerto | Rol |
|------------|-------|--------|-----|
| **API 1 — Matrix API** | Go 1.22 · Fiber v2 · golang-jwt | `3000` | Rotación 90°, factorización QR, orquestación |
| **API 2 — Stats API** | Node.js 20 · Express 4 · jsonwebtoken | `4000` | Estadísticas: max, min, promedio, suma, diagonal |

El detalle de la especificación está en **[`specs/design.md`](specs/design.md)** y los
contratos formales OpenAPI 3.0 en **[`specs/openapi-go.yaml`](specs/openapi-go.yaml)**
y **[`specs/openapi-node.yaml`](specs/openapi-node.yaml)**.

---

## 🚀 Ejecución rápida (Docker Compose)

Requisito: Docker + Docker Compose.

```bash
# 1. (opcional) configurar secretos
cp .env.example .env

# 2. levantar ambos servicios
docker compose up --build
```

Esto inicia `stats-api` (:4000) y `matrix-api` (:3000). La Matrix API espera a que
la Stats API esté *healthy* antes de arrancar.

### Probar el flujo completo

```bash
# 1. Obtener un token JWT desde la Matrix API
TOKEN=$(curl -s -X POST http://localhost:3000/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq -r .token)

# 2. Enviar una matriz para procesar (rotación + QR + estadísticas)
curl -s -X POST http://localhost:3000/api/v1/process \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"matrix":[[1,2,3],[4,5,6]]}' | jq
```

En PowerShell (Windows) puedes usar el script incluido:

```powershell
./scripts/smoke-test.ps1
```

### Respuesta de ejemplo

```json
{
  "original": [[1,2,3],[4,5,6]],
  "rotated":  [[4,1],[5,2],[6,3]],
  "qr": {
    "Q": [[-0.243,  0.970], [-0.970, -0.243]],
    "R": [[-4.123, -5.335], [0, -0.728]]
  },
  "statistics": {
    "max": 6, "min": 1, "average": 3.5, "sum": 21, "count": 6,
    "diagonal": {
      "anyDiagonal": false,
      "perMatrix": [
        { "name": "original", "isDiagonal": false },
        { "name": "rotated",  "isDiagonal": false },
        { "name": "Q",        "isDiagonal": false },
        { "name": "R",        "isDiagonal": false }
      ]
    }
  }
}
```

---

## 🔌 Endpoints

### API 1 — Matrix API (`:3000`)

| Método | Ruta | Auth | Descripción |
|--------|------|------|-------------|
| `GET`  | `/health` | — | Healthcheck |
| `POST` | `/login` | — | Valida credenciales demo y emite un JWT |
| `POST` | `/api/v1/process` | Bearer JWT | Rota 90°, factoriza QR y agrega estadísticas |

### API 2 — Stats API (`:4000`)

| Método | Ruta | Auth | Descripción |
|--------|------|------|-------------|
| `GET`  | `/health` | — | Healthcheck |
| `POST` | `/api/v1/statistics` | Bearer JWT | Calcula max, min, promedio, suma y diagonal |

---

## 🔐 Seguridad (JWT)

- Algoritmo **HS256** con secreto compartido vía `JWT_SECRET` (idéntico en ambas APIs).
- `POST /login` en la Matrix API valida credenciales demo (`admin` / `admin123` por
  defecto, configurables con `AUTH_USERNAME` / `AUTH_PASSWORD`) y emite el token.
- La Matrix API firma un **token de servicio** (`sub: go-service`) para autenticarse
  contra la Stats API en cada llamada interna.
- Toda petición a `/api/v1/*` sin `Authorization: Bearer <token>` válido recibe `401`.

> ⚠️ El secreto por defecto es solo para desarrollo. En producción usar un secreto
> fuerte vía variable de entorno o gestor de secretos.

---

## 🧮 Operaciones matemáticas

- **Rotación 90° (horario):** para `A` de `m×n` el resultado es `n×m` con
  `R[i][j] = A[m-1-j][i]`.
- **Factorización QR (`A = Q·R`):** Gram-Schmidt modificado, sin dependencias
  externas. `Q` con columnas ortonormales, `R` triangular superior. Las pruebas
  verifican los invariantes `Q·R ≈ A`, ortonormalidad de `Q` y triangularidad de `R`.
- **Estadísticas:** cálculo en una sola pasada `O(N)` de max, min, suma y promedio
  sobre todos los valores; verificación de matriz diagonal por matriz.

---

## 🧪 Pruebas

### API Go (unitarias + integración)

```bash
cd api-go
go test ./...
```

- `internal/matrix`: rotación, QR (reconstrucción, ortonormalidad, triangularidad), validación.
- `internal/auth`: emisión/validación de JWT.
- `main_test.go`: integración de endpoints (`/login`, `/api/v1/process`) con la
  Stats API mockeada usando `app.Test` de Fiber.

### API Node (unitarias + integración)

```bash
cd api-node
npm install
npm test
```

- `tests/statistics.test.js`: estadísticas y verificación de matriz diagonal.
- `tests/api.test.js`: integración HTTP con `supertest` (auth 401, cálculo 200, 400).

---

## 📁 Estructura del proyecto

```
RetoInter/
├── docker-compose.yml
├── .env.example
├── README.md
├── specs/                      # Spec-Driven Design
│   ├── design.md               # Especificación funcional que guía el código
│   ├── openapi-go.yaml         # Contrato OpenAPI 3.0 — Matrix API
│   └── openapi-node.yaml       # Contrato OpenAPI 3.0 — Stats API
├── scripts/
│   └── smoke-test.ps1          # Prueba end-to-end (PowerShell)
├── api-go/                     # API 1 — Go + Fiber
│   ├── main.go / main_test.go
│   ├── internal/{config,auth,matrix,client,handlers}
│   └── Dockerfile
└── api-node/                   # API 2 — Node + Express
    ├── src/{server,app,auth,statistics,config}.js
    ├── tests/{statistics,api}.test.js
    └── Dockerfile
```

---

## 🤖 Herramientas de IA / Agentes usadas

Este proyecto se desarrolló con **Spec-Driven Design** asistido por IA:

- **Claude Code (Anthropic, modelo Claude Opus 4.8)** — agente de codificación
  usado para generar el diseño, los contratos OpenAPI, la implementación de ambas
  APIs, las pruebas y la contenerización a partir de la especificación del reto.
- **Flujo Spec-Driven**: primero se redactó la especificación funcional
  (`specs/design.md`) y los contratos **OpenAPI 3.0** (Open Specs); la
  implementación se construyó para satisfacer esos contratos, y las pruebas
  validan los invariantes definidos en la especificación.
- El ecosistema **OpenSpec** (skills de propose/apply/archive) estuvo disponible
  en el entorno del agente como soporte al flujo guiado por especificaciones.

---

## ⚙️ Variables de entorno

| Variable | Servicio | Default | Descripción |
|----------|----------|---------|-------------|
| `JWT_SECRET` | ambos | `super-secret-shared-key-change-me` | Secreto HS256 compartido |
| `PORT` | ambos | `3000` / `4000` | Puerto de escucha |
| `STATS_API_URL` | Matrix API | `http://stats-api:4000` | URL de la Stats API |
| `AUTH_USERNAME` | Matrix API | `admin` | Usuario demo para `/login` |
| `AUTH_PASSWORD` | Matrix API | `admin123` | Password demo para `/login` |
