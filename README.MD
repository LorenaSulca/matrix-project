# Matrix QR Factorization & Statistics APIs

Sistema completo de tres servicios que trabajan en conjunto para procesar matrices: una API en Go que realiza factorización QR, una API en Node.js que calcula estadísticas, y un frontend en Vue.js.

## Arquitectura

```
Vue Frontend → API Go (Factorización QR) → API Node.js (Estadísticas) → Respuesta
```

### Servicios

1. **vue-front** (Puerto 5173)
   - **Función**: Interfaz de usuario para entrada de matrices
   - **Framework**: Vue.js 3
   - **Puerto**: 5173 (development) / 80 (production)

2. **go-back** (Puerto 8081)
   - **Función**: Factorización QR de matrices rectangulares
   - **Algoritmo**: Gram-Schmidt modificado
   - **Framework**: Gin
   - **Endpoint**: `POST /rotate`

3. **node-back** (Puerto 3000)
   - **Función**: Cálculo de estadísticas de matrices
   - **Framework**: Express
   - **Endpoint**: `POST /data`

## Despliegue Local

### For local
```bash
docker-compose up -d
```

**URLs locales:**
- Frontend: http://localhost:5173
- API Go: http://localhost:8081
- API Node.js: http://localhost:3000

## Despliegue en Google Cloud Platform (GCP)

### Prerrequisitos
```bash
# Instalar Google Cloud CLI y autenticarse
gcloud auth login
gcloud config set project YOUR_PROJECT_ID
```

### NODE
```bash
gcloud run deploy node-back --source ./node-back --platform managed --region us-central1 --allow-unauthenticated --port 3000
```

### GO
```bash
gcloud run deploy go-back --source ./go-back --platform managed --region us-central1 --allow-unauthenticated --port 8081
```



### VUE (cambiar env con la url deployada de GO y Node, por que VUE no se puede cambiar tras despliegue)

**⚠️ Importante:** Configurar las variables de entorno antes del despliegue:

```bash
# En vue-front/.env configurar:
# VITE_API_GO_URL=https://go-back-[hash]-uc.a.run.app/rotate
# VITE_API_NODE_URL=https://node-back-[hash]-uc.a.run.app/data
```

```bash
gcloud run deploy vue-front --source ./vue-front --platform managed --region us-central1 --allow-unauthenticated --port 80
```

#### Update env variables NODE
```bash
gcloud run services update node-back --region us-central1 --set-env-vars FRONTEND_URL=FRONTEND_URL
```

#### Update env variables GO
```bash
gcloud run services update go-back --region us-central1 --set-env-vars FRONTEND_URL=FRONTEND_URL
```

## Configuración

### Variables de Entorno

**node-back/.env:**
```env
PORT=3000
FRONTEND_URL=http://localhost:5173
```

**go-back/.env:**
```env
PORT=8081
FRONTEND_URL=http://localhost:5173
```

**vue-front/.env:**
```env
VITE_API_GO_URL=http://localhost:8081/rotate
VITE_API_NODE_URL=http://localhost:3000/data
```

## API Usage

### API Go - Factorización QR

**Endpoint:** `POST /rotate`

**Request:**
```json
{
  "matrix": [
    [1, 2, 3],
    [4, 5, 6],
    [7, 8, 10]
  ]
}
```

**Response:**
```json
{
  "q": [
    [0.123, 0.456, 0.789],
    [0.492, 0.541, 0.246],
    [0.861, 0.705, -0.567]
  ],
  "r": [
    [8.124, 9.601, 11.832],
    [0, 0.904, 1.808],
    [0, 0, 0.904]
  ],
  "error": ""
}
```

### API Node.js - Estadísticas

**Endpoint:** `POST /data`

**Request:**
```json
[
  [1, 2],
  [3, 4]
]
```

**Response:**
```json
{
  "max": 4,
  "min": 1,
  "sum": 10,
  "avr": 2.5,
  "isDiagonal": false
}
```

## Testing

### Testing local

```bash
# Node.js
cd node-back && npm test

# Go
cd go-back && go test -v
```