# Spec-Driven Design — Sistema de Procesamiento de Matrices

> Este documento es la **especificación que guía la implementación** (Spec-Driven
> Design). El código de ambas APIs se construyó para satisfacer estos contratos.
> Los contratos formales OpenAPI 3.0 están en
> [`openapi-go.yaml`](./openapi-go.yaml) y [`openapi-node.yaml`](./openapi-node.yaml).

## 1. Objetivo

Sistema compuesto por **dos APIs RESTful** conectadas por HTTP que reciben una
matriz rectangular, la transforman (rotación 90° + factorización QR) y calculan
estadísticas sobre las matrices resultantes. Ambas APIs están protegidas con JWT
y se ejecutan de forma integrada con Docker Compose.

## 2. Componentes

| Componente | Lenguaje / Framework | Puerto | Responsabilidad |
|------------|----------------------|--------|-----------------|
| **API 1 — Matrix API** | Go 1.22 + Fiber v2 | `3000` | Recibe la matriz, calcula rotación 90° y QR (`A = QR`), orquesta la llamada a la API 2 |
| **API 2 — Stats API**  | Node.js 20 + Express 4 | `4000` | Recibe las matrices y calcula max, min, promedio, suma total y verificación de matriz diagonal |

## 3. Flujo de datos (contrato de interacción)

```
Cliente
   │  POST /login  { username, password }
   ▼
┌─────────────────────────┐
│  API 1 (Go / Fiber)     │  ── valida credenciales → emite JWT (HS256)
│                         │
│  POST /api/v1/process   │  ◄── Bearer JWT del cliente
│   { "matrix": [[...]] } │
│                         │   1. valida JWT
│                         │   2. rota 90° (clockwise)
│                         │   3. factoriza QR (Gram-Schmidt modificado)
│                         │   4. firma un JWT de servicio
│                         │   5. POST http → API 2                       │
└───────────┬─────────────┘
            │  POST /api/v1/statistics  (Bearer JWT de servicio)
            │  { "matrices": [ {name,data}, ... ] }
            ▼
┌─────────────────────────┐
│  API 2 (Node / Express) │   valida JWT → calcula estadísticas
│                         │   devuelve { statistics }
└───────────┬─────────────┘
            │  respuesta agregada
            ▼
Cliente  { original, rotated, qr:{Q,R}, statistics }
```

## 4. Reglas de negocio (especificación funcional)

### 4.1 Validación de entrada (API 1)
- `matrix` es obligatorio, debe ser un **array de arrays de números**.
- Debe ser **rectangular**: todas las filas con la misma longitud.
- No puede estar vacía ni contener valores no numéricos.

### 4.2 Rotación 90° (clockwise) — API 1
Para una matriz `A` de `m×n`, el resultado `R` es `n×m` donde
`R[i][j] = A[m-1-j][i]`.

```
A = [[1,2,3],          R = [[4,1],
     [4,5,6]]               [5,2],
                            [6,3]]
```

### 4.3 Factorización QR (`A = QR`) — API 1
- Se usa **Gram-Schmidt modificado** (sin dependencias externas).
- Para `A` de `m×n` (con `m ≥ n`): `Q` es `m×n` con columnas ortonormales y
  `R` es `n×n` triangular superior.
- Si una columna es linealmente dependiente (pivote ≈ 0) se asigna columna nula
  en `Q` para evitar división por cero.
- Invariante verificable: `Q · R ≈ A`.

### 4.4 Estadísticas (API 2)
Sobre el conjunto de **todos los valores** de **todas** las matrices recibidas:
- **max**: valor máximo.
- **min**: valor mínimo.
- **average**: promedio (suma / cantidad de elementos).
- **sum**: suma total.
- **diagonal**: por cada matriz se indica `isDiagonal`; `anyDiagonal` es `true`
  si al menos una matriz es diagonal.
  - Una matriz es **diagonal** si es cuadrada y todos los elementos fuera de la
    diagonal principal son 0 (con tolerancia `1e-9` para flotantes).

## 5. Seguridad (JWT)
- Algoritmo **HS256**, secreto compartido vía `JWT_SECRET`.
- API 1 expone `POST /login` que valida credenciales demo y emite el token.
- API 1 firma un **token de servicio** (`sub: go-service`) para llamar a la API 2.
- Ambas APIs rechazan peticiones sin `Authorization: Bearer <token>` válido con
  `401`.

## 6. No-funcionales
- Cálculo de estadísticas en **una sola pasada** O(N) sobre los elementos.
- Contenerización con Docker (multi-stage en Go) y orquestación con
  `docker-compose`.
- Pruebas unitarias e integración en ambos servicios.
