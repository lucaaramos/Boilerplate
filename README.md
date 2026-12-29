# Indie App Factory — Boilerplate

Boilerplate reutilizable diseñado como base para lanzar múltiples aplicaciones móviles (iOS y Android) de forma rápida, separando estrictamente la **infraestructura reutilizable** (autenticación, base de datos, middlewares, logging, monetización, notificaciones) de la **lógica de dominio específica** de cada aplicación.

> Para consultar la visión arquitectónica completa del monorepo (incluyendo los módulos planificados de Mobile, RevenueCat y Expo Push), revisa [`architecture.md`](./architecture.md).

---

## Estado actual del repositorio

Actualmente el repositorio implementa la **base completa del monorepo** (Backend en Go + App Móvil en React Native/Expo + PostgreSQL + Docker Compose):

- **Implementado:**
  - **Backend (`backend/`):**
    - API REST en Go con arquitectura limpia (`Handler -> Service -> Repository`).
    - Configuración fail-fast por variables de entorno, logging estructurado (`slog`) y pool de conexiones PostgreSQL (`pgxpool`).
    - Middlewares de recuperación de panics, CORS y autenticación JWT (`Bearer`).
    - Módulo `auth` completo: registro, login, renovación de tokens (`refresh`) y perfil del usuario autenticado (`me`), con tests unitarios.
    - Módulo `users` completo: registro (`UPSERT`) y eliminación de `device_tokens` para Expo Push Notifications, con tests unitarios.
    - Módulo `billing`: recepción de webhooks de RevenueCat con validación de secreto en tiempo constante, idempotencia transaccional y sincronización de `users.is_pro` / `pro_expires_at`, con tests unitarios.
    - Cliente `push`: integración con Expo Push Notifications API v2 (`ExpoClient.SendToUser`) con tests usando `httptest.NewServer`.
    - Migraciones SQL iniciales para usuarios, tokens de dispositivos y eventos de suscripción.
    - Entorno contenerizado con `Dockerfile` multi-stage y `docker-compose.yml`.
  - **Mobile (`mobile/`):**
    - Proyecto Expo + TypeScript estricto + Expo Router + NativeWind (Tailwind CSS) + Zustand + TanStack Query + Axios.
    - Configuración dinámica por entorno en `app.config.ts` (`EXPO_PUBLIC_*`).
    - Capa core reutilizable (`src/core/`): cliente Axios con cola de refresh automático de JWT en `401`, store de autenticación con `expo-secure-store`, wrapper seguro de RevenueCat (con fallback automático para Expo Go), registro de Expo Push Tokens y componentes UI base (`Button`, `Input`, `ScreenContainer`, `Card`).
    - Rutas base: `(auth)/login`, `(auth)/register`, `(tabs)/index`, `(tabs)/settings` y modal `paywall`.
- **Planificado (definido en `architecture.md`):**
  - Rate limiting en middleware y módulos de negocio específicos de cada nicho (`backend/internal/modules/` y `mobile/src/features/`).

---

## Stack tecnológico

- **Mobile (`mobile/`):** React Native + Expo (`~52`) + TypeScript (`strict`) + Expo Router + NativeWind (Tailwind CSS) + Zustand + TanStack Query + Axios + `expo-secure-store` + `expo-notifications` + `react-native-purchases` (RevenueCat)
- **Backend (`backend/`):** Go `1.26.0` (router estándar `net/http` `ServeMux` con enrutamiento por método y ruta)
- **Base de datos:** PostgreSQL `16` (`postgres:16-alpine`) + driver [`pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`)
- **Autenticación y seguridad:**
  - [`golang-jwt/jwt/v5`](https://github.com/golang-jwt/jwt) (JWT firmados con `HS256`)
  - [`golang.org/x/crypto/bcrypt`](https://pkg.go.dev/golang.org/x/crypto/bcrypt) (hashing de contraseñas)
- **Logging:** `log/slog` (biblioteca estándar de Go)
- **Migraciones SQL:** Archivos compatibles con `golang-migrate` (`.up.sql` / `.down.sql`)
- **Infraestructura:** Docker (build multi-stage en Alpine `3.21`) + Docker Compose

---

## Estructura del proyecto

```text
.
├── .env.example                                  # Plantilla de variables de entorno
├── .gitignore                                    # Archivos ignorados por Git (.env, binarios, etc.)
├── architecture.md                               # Diseño de arquitectura objetivo del monorepo
├── docker-compose.yml                            # Orquestación local de PostgreSQL y la API Go
├── README.md                                     # Documentación del proyecto
├── mobile/                                       # App móvil en Expo (React Native + TypeScript)
│   ├── .env.example                              # Variables de entorno EXPO_PUBLIC_*
│   ├── app.config.ts                             # Configuración dinámica de Expo por entorno
│   ├── package.json                              # Dependencias y scripts de la app móvil
│   ├── tsconfig.json                             # TypeScript estricto + alias @/*
│   ├── app/                                      # Rutas (Expo Router)
│   │   ├── _layout.tsx                           # QueryClientProvider, hydrate() y protección de rutas
│   │   ├── paywall.tsx                           # Modal de suscripción (RevenueCat)
│   │   ├── (auth)/                               # Flujo de autenticación (login, register)
│   │   └── (tabs)/                               # Navegación principal (index, settings)
│   └── src/
│       ├── core/                                 # [REUTILIZABLE] Infraestructura móvil base
│       │   ├── api/                              # Cliente Axios, interceptores JWT y tipos de error
│       │   ├── auth/                             # Store Zustand, servicio auth y hook useAuth
│       │   ├── billing/                          # Wrapper RevenueCat (con fallback Expo Go) y useSubscription
│       │   ├── notifications/                    # Hook usePushNotifications (Expo Push Token)
│       │   └── ui/                               # Button, Input, ScreenContainer, Card (NativeWind)
│       └── features/                             # [NICHO] Módulos específicos de cada app
└── backend/
    ├── Dockerfile                                # Build multi-stage del binario Go sobre Alpine
    ├── go.mod                                    # Definición del módulo y dependencias Go
    ├── go.sum                                    # Checksums de dependencias Go
    ├── cmd/
    │   └── api/
    │       └── main.go                           # Entrypoint, DI, rutas HTTP y graceful shutdown
    ├── migrations/
    │   ├── 000001_init_base_tables.up.sql        # Creación de tablas base e índices
    │   └── 000001_init_base_tables.down.sql      # Reversión de tablas base e índices
    └── internal/
        ├── core/
        │   ├── auth/                             # Dominio de autenticación (Handler -> Service -> Repo)
        │   │   ├── handler.go                    # Endpoints HTTP y mapeo de errores
        │   │   ├── model.go                      # Entidad User, DTOs y errores de dominio
        │   │   ├── repository.go                 # Interfaz Repository e implementación PostgreSQL
        │   │   ├── service.go                    # Reglas de negocio, bcrypt y ciclo de vida JWT
        │   │   └── service_test.go               # Tests unitarios del flujo de autenticación
        │   └── users/                            # Gestión de device tokens de usuario
        │       ├── handler.go                    # Endpoints HTTP para device tokens
        │       ├── model.go                      # Entidad DeviceToken, DTOs y errores de dominio
        │       ├── repository.go                 # UPSERT, DELETE y consulta de tokens por usuario
        │       ├── service.go                    # Validaciones de plataforma y token
        │       └── service_test.go               # Tests unitarios de device tokens
        └── platform/                             # Infraestructura transversal reutilizable
            ├── billing/                          # Webhooks de RevenueCat (idempotentes)
            │   ├── handler.go                    # Endpoint webhook + verificación de Authorization
            │   ├── model.go                      # Payload RevenueCat y tipos de acción
            │   ├── repository.go                 # Transacción SQL (subscription_events + users)
            │   ├── service.go                    # Reglas de eventos, UUID y constante de tiempo
            │   └── service_test.go               # Tests unitarios de webhooks RevenueCat
            ├── config/
            │   └── config.go                     # Carga y validación de variables de entorno
            ├── database/
            │   └── postgres.go                   # Inicialización y configuración de pgxpool
            ├── logger/
            │   └── logger.go                     # Logger estructurado con log/slog
            ├── middleware/
            │   ├── auth.go                       # Middleware JWT Bearer
            │   ├── context.go                    # Helpers para user_id en context.Context
            │   ├── cors.go                       # Cabeceras CORS y manejo de OPTIONS
            │   └── recovery.go                   # Recuperación de panics con stack trace
            ├── push/                             # Cliente de Expo Push Notifications API v2
            │   ├── expo.go                       # ExpoClient.SendToUser y manejo de tickets
            │   └── expo_test.go                  # Tests unitarios con httptest.NewServer
            └── response/
                └── response.go                   # Respuestas JSON y formato estándar de errores
```

---

## Detalle de componentes

### 1. Entrypoint y servidor HTTP (`backend/cmd/api/main.go`)
- Carga y valida la configuración antes de iniciar (falla rápido si faltan variables críticas).
- Inicializa el logger global (`slog.SetDefault`) y el pool de conexiones a PostgreSQL.
- Realiza inyección de dependencias manual del módulo `auth` (`PostgresRepository -> Service -> Handler`).
- Registra las rutas en `http.NewServeMux()` y aplica la cadena global de middlewares en orden: `Recovery -> CORS -> Router`.
- Configura timeouts defensivos en `http.Server`:
  - `ReadHeaderTimeout`: `5s`
  - `ReadTimeout`: `15s`
  - `WriteTimeout`: `15s`
  - `IdleTimeout`: `60s`
- Implementa **graceful shutdown** escuchando señales `SIGINT` y `SIGTERM`, drenando conexiones activas con un timeout de `10s`.

### 2. Plataforma (`backend/internal/platform/`)
- **`config`**: Lee variables de entorno, aplica valores por defecto para `ENV` (`development`) y `PORT` (`8080`), exige `DATABASE_URL`, `JWT_ACCESS_SECRET` y `JWT_REFRESH_SECRET`, y valida que `ENV` sea `development`, `staging` o `production`.
- **`database`**: Crea un `pgxpool.Pool` con `MaxConns: 15`, `MinConns: 2`, `MaxConnLifetime: 1h`, `MaxConnIdleTime: 30m`, `HealthCheckPeriod: 1m`, y verifica la conexión con un `Ping` de `5s` al arrancar.
- **`logger`**: En `production` emite logs en formato **JSON** con nivel `INFO`; en `development` y `staging` emite texto legible en consola con nivel `DEBUG`.
- **`middleware`**:
  - `AuthJWT`: Valida el header `Authorization: Bearer <token>`, verifica firma `HMAC`, expiración y que el claim `type` sea `"access"`. Inyecta el `user_id` (`sub`) en el `context.Context`.
  - `context`: Expone `WithUserID` y `UserIDFromContext` usando una clave tipada privada.
  - `CORS`: Permite `*` en origen, métodos `GET, POST, PUT, PATCH, DELETE, OPTIONS` y headers `Authorization, Content-Type, Accept`. Responde `204 No Content` a solicitudes `OPTIONS`.
  - `Recovery`: Intercepta cualquier `panic` en los handlers, registra método, ruta y stack trace, y devuelve `500 INTERNAL_SERVER_ERROR`.
- **`response`**: Estandariza las respuestas JSON (`Content-Type: application/json; charset=utf-8`) y el sobre de error:
  ```json
  {
    "error": {
      "code": "ERROR_CODE",
      "message": "Descripción legible del error"
    }
  }
  ```

### 3. Módulo de Autenticación (`backend/internal/core/auth/`)
- **Validaciones de negocio (`service.go`)**:
  - Normalización de email (`trim` + minúsculas) y validación de formato con `net/mail`.
  - Contraseñas entre **8 caracteres** mínimo y **72 bytes** máximo (límite de `bcrypt`).
  - Hashing de contraseñas con `bcrypt.DefaultCost`.
  - Tokens JWT (`HS256`) con secretos independientes:
    - **Access Token:** TTL de `15 minutos` (`type: "access"`).
    - **Refresh Token:** TTL de `30 días` (`type: "refresh"`).
- **Persistencia (`repository.go`)**:
  - Consultas SQL parametrizadas puras sobre `pgxpool` (`CreateUser`, `GetUserByEmail`, `GetUserByID`).
  - Traducción de violación de unicidad de PostgreSQL (`23505`) a `ErrEmailAlreadyExists` y `pgx.ErrNoRows` a `ErrUserNotFound`.
- **Handlers HTTP (`handler.go`)**:
  - Decodificación JSON estricta con `DisallowUnknownFields()`.
  - Mapeo explícito de errores de dominio a códigos HTTP (`400`, `401`, `404`, `409`, `500`).
- **Tests (`service_test.go`)**:
  - Suite `TestAuthServiceFlow` usando un repositorio en memoria (`memoryRepo`) que valida emails inválidos, contraseñas cortas, registro exitoso con normalización, correos duplicados, login fallido y exitoso, rechazo de access token en `/refresh`, renovación de tokens y consulta `GetMe`.

---

## Base de datos y migraciones

La migración inicial (`backend/migrations/000001_init_base_tables.up.sql`) habilita la extensión `pgcrypto` (para `gen_random_uuid()`) y crea tres tablas base:

| Tabla | Propósito | Columnas principales |
| --- | --- | --- |
| `users` | Cuentas de usuario y estado de suscripción Pro | `id` (UUID PK), `email` (UNIQUE), `password_hash`, `is_pro`, `pro_expires_at`, `created_at`, `updated_at` |
| `device_tokens` | Tokens de dispositivos para Expo Push Notifications | `id` (UUID PK), `user_id` (FK -> `users.id` ON DELETE CASCADE), `expo_push_token` (UNIQUE), `platform`, `created_at`, `updated_at` |
| `subscription_events` | Registro auditable de eventos/webhooks de suscripción (RevenueCat) | `id` (UUID PK), `user_id` (FK -> `users.id` ON DELETE SET NULL), `event_id` (UNIQUE), `event_type`, `product_id`, `store`, `expires_at`, `raw_payload` (JSONB), `created_at` |

Índices creados: `idx_users_email`, `idx_device_tokens_user_id` e `idx_subscription_events_user_id`.  
La migración inversa (`000001_init_base_tables.down.sql`) elimina los índices y tablas en orden seguro de dependencias.

---

## Endpoints de la API

| Método | Ruta | Autenticación | Descripción |
| --- | --- | --- | --- |
| `GET` | `/health` | Pública | Verifica salud de la API y ejecuta un `Ping` (`2s`) a PostgreSQL |
| `POST` | `/api/v1/auth/register` | Pública | Registra un usuario y retorna usuario + par de tokens JWT |
| `POST` | `/api/v1/auth/login` | Pública | Autentica credenciales y retorna usuario + par de tokens JWT |
| `POST` | `/api/v1/auth/refresh` | Pública | Valida un `refresh_token` y emite un nuevo par de tokens |
| `GET` | `/api/v1/users/me` | `Bearer <access_token>` | Retorna el perfil público del usuario autenticado |
| `POST` | `/api/v1/users/device-token` | `Bearer <access_token>` | Registra o reasigna (`UPSERT`) un Expo Push Token (`ios` \| `android`) |
| `DELETE` | `/api/v1/users/device-token` | `Bearer <access_token>` | Elimina un Expo Push Token asociado al usuario autenticado |
| `POST` | `/api/v1/webhooks/revenuecat` | `Authorization: <secret>` o `Bearer <secret>` | Procesa webhooks de RevenueCat de forma idempotente y actualiza `is_pro` |

### Ejemplos de payloads y respuestas

- **`GET /health`** -> `200 OK` (`503 Service Unavailable` si falla la BD):
  ```json
  { "status": "ok", "database": "up" }
  ```

- **`POST /api/v1/auth/register`** (`201 Created`) / **`POST /api/v1/auth/login`** (`200 OK`):
  ```json
  // Request
  { "email": "user@example.com", "password": "password123" }

  // Response
  {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "is_pro": false,
      "pro_expires_at": null
    },
    "access_token": "<jwt>",
    "refresh_token": "<jwt>",
    "token_type": "Bearer",
    "expires_in": 900
  }
  ```

- **`POST /api/v1/auth/refresh`** (`200 OK`):
  ```json
  // Request
  { "refresh_token": "<jwt>" }

  // Response
  {
    "access_token": "<jwt>",
    "refresh_token": "<jwt>",
    "token_type": "Bearer",
    "expires_in": 900
  }
  ```

- **`GET /api/v1/users/me`** (`200 OK`, requiere header `Authorization: Bearer <access_token>`):
  ```json
  {
    "id": "uuid",
    "email": "user@example.com",
    "is_pro": false,
    "pro_expires_at": null
  }
  ```

- **`POST /api/v1/users/device-token`** (`200 OK`, requiere `Bearer <access_token>`):
  ```json
  // Request
  { "expo_push_token": "ExponentPushToken[xxxxxxxxxxxxxxxxxxxxxx]", "platform": "ios" }

  // Response
  {
    "id": "uuid",
    "expo_push_token": "ExponentPushToken[xxxxxxxxxxxxxxxxxxxxxx]",
    "platform": "ios",
    "updated_at": "2026-12-21T22:00:00Z"
  }
  ```

- **`DELETE /api/v1/users/device-token`** (`200 OK`, requiere `Bearer <access_token>`):
  ```json
  // Request
  { "expo_push_token": "ExponentPushToken[xxxxxxxxxxxxxxxxxxxxxx]" }

  // Response
  { "status": "deleted" }
  ```

- **`POST /api/v1/webhooks/revenuecat`** (`200 OK`, requiere `Authorization: <REVENUECAT_WEBHOOK_SECRET>` o `Bearer <REVENUECAT_WEBHOOK_SECRET>`):
  ```json
  // Request (payload estándar de RevenueCat; permite campos adicionales)
  {
    "api_version": "1.0",
    "event": {
      "id": "evt_123",
      "type": "INITIAL_PURCHASE",
      "app_user_id": "uuid-del-usuario",
      "product_id": "pro_monthly",
      "store": "APP_STORE",
      "expiration_at_ms": 1893456000000
    }
  }

  // Response
  { "status": "ok" }
  ```

### Códigos de error frecuentes
`INVALID_JSON` (`400`), `INVALID_BODY` (`400`), `INVALID_EMAIL` (`400`), `INVALID_PASSWORD` (`400`), `INVALID_PUSH_TOKEN` (`400`), `INVALID_PLATFORM` (`400`), `UNAUTHORIZED` (`401`), `INVALID_TOKEN` (`401`), `INVALID_CREDENTIALS` (`401`), `INVALID_REFRESH_TOKEN` (`401`), `USER_NOT_FOUND` (`404`), `EMAIL_ALREADY_EXISTS` (`409`), `INTERNAL_SERVER_ERROR` (`500`), `DATABASE_UNAVAILABLE` (`503`).

---

## Variables de entorno

Copia `.env.example` a `.env` antes de levantar el entorno:

```bash
cp .env.example .env
```

| Variable | Obligatoria | Valor por defecto | Descripción |
| --- | --- | --- | --- |
| `ENV` | No | `development` | Entorno de ejecución: `development`, `staging` o `production` |
| `PORT` | No | `8080` | Puerto HTTP en el que escucha la API |
| `POSTGRES_USER` | No (Docker) | `postgres` | Usuario de PostgreSQL usado por `docker-compose.yml` |
| `POSTGRES_PASSWORD` | No (Docker) | `postgres` | Contraseña de PostgreSQL usada por `docker-compose.yml` |
| `POSTGRES_DB` | No (Docker) | `boilerplate` | Nombre de la base de datos en `docker-compose.yml` |
| `DATABASE_URL` | **Sí** | — | Cadena de conexión PostgreSQL (host `db` en Docker, `localhost` en local) |
| `JWT_ACCESS_SECRET` | **Sí** | — | Clave secreta para firmar/validar access tokens |
| `JWT_REFRESH_SECRET` | **Sí** | — | Clave secreta para firmar/validar refresh tokens |
| `REVENUECAT_WEBHOOK_SECRET` | **Sí** en `staging`/`production` | `dev-revenuecat-webhook-secret` (en `development`) | Secreto compartido para validar el header `Authorization` de webhooks de RevenueCat |

---

## Cómo ejecutar el proyecto

### Opción 1: Con Docker Compose (recomendado)

Levanta PostgreSQL (`boilerplate-db`) con healthcheck y volumen persistente `postgres_data`, y construye/inicia la API (`boilerplate-api`):

```bash
cp .env.example .env
docker compose up --build
```

El `Dockerfile` utiliza un build multi-stage (`golang:1.26-alpine` -> `alpine:3.21`), compila un binario estático (`CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w"`) y lo ejecuta con un usuario sin privilegios (`app`) exponiendo el puerto `8080`.

### Aplicar migraciones

Las migraciones no se ejecutan automáticamente al arrancar el servidor. Puedes aplicarlas usando `golang-migrate` o directamente con `psql` dentro del contenedor de PostgreSQL:

```bash
# Usando psql a través de Docker Compose
docker compose exec -T db psql -U postgres -d boilerplate < backend/migrations/000001_init_base_tables.up.sql

# O usando golang-migrate (si lo tienes instalado)
migrate -path backend/migrations -database "postgres://postgres:postgres@localhost:5432/boilerplate?sslmode=disable" up
```

### Opción 2: Ejecutar el backend en local (sin contenedor para la API)

Asegúrate de tener PostgreSQL corriendo (por ejemplo, `docker compose up -d db`), exporta las variables de entorno usando `localhost` en `DATABASE_URL` y ejecuta:

```bash
cd backend
export ENV=development
export PORT=8080
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/boilerplate?sslmode=disable"
export JWT_ACCESS_SECRET="change-me-access-secret-at-least-32-chars"
export JWT_REFRESH_SECRET="change-me-refresh-secret-at-least-32-chars"

go run ./cmd/api
```

### Ejecutar los tests del backend

```bash
cd backend
go test -v ./...
```

---

## Cómo ejecutar la app móvil (`mobile/`) contra el backend local

### 1. Levantar el backend y aplicar migraciones

Desde la raíz del monorepo:

```bash
cp .env.example .env
docker compose up --build -d
docker compose exec -T db psql -U postgres -d boilerplate < backend/migrations/000001_init_base_tables.up.sql
```

### 2. Configurar variables de entorno e instalar dependencias de `mobile/`

```bash
cd mobile
cp .env.example .env
npm install
```

Ajusta `EXPO_PUBLIC_API_URL` en `mobile/.env` según dónde ejecutes la app:
- **Simulador iOS (macOS):** `http://localhost:8080`
- **Emulador Android:** `http://10.0.2.2:8080`
- **Dispositivo físico en la misma red Wi-Fi:** `http://<IP_LOCAL_DE_TU_PC>:8080`

> Nota: Si dejas vacías `EXPO_PUBLIC_REVENUECAT_IOS_KEY` / `EXPO_PUBLIC_REVENUECAT_ANDROID_KEY` o corres en **Expo Go**, el wrapper de RevenueCat degrada automáticamente a modo simulado sin crashear.

### 3. Iniciar Expo y verificar tipos

```bash
# Verificar TypeScript estricto
npm run typecheck

# Iniciar servidor de desarrollo Expo
npm start
# O abrir directamente en simulador/emulador:
npm run ios
npm run android
```
