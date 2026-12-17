# Indie App Factory — Boilerplate Architecture

## 1. Objetivo del Proyecto
Este repositorio es un boilerplate reutilizable (monorepo) para lanzar múltiples aplicaciones móviles livianas (iOS y Android) de forma rápida. La arquitectura separa estrictamente la **infraestructura base** (auth, pagos, push notifications, networking, UI base) de la **lógica de dominio específica** de cada app.

---

## 2. Stack Tecnológico
* **Mobile:** React Native + Expo (Managed Workflow) + TypeScript + Expo Router.
* **Estado y Networking (Mobile):** Zustand (estado global liviano) + TanStack Query (cache y fetching) + Axios.
* **UI:** NativeWind (Tailwind CSS para React Native) + componentes base propios.
* **Backend:** Go (Golang) con arquitectura limpia (Handler -> Service -> Repository).
* **Base de Datos:** PostgreSQL + `golang-migrate` para migraciones SQL.
* **Monetización:** RevenueCat (SDK en Mobile + Webhooks en Go para sincronizar suscripciones).
* **Notificaciones:** Expo Push Notifications Service.
* **Infraestructura:** Docker + Docker Compose (desarrollo local y despliegue).

---

## 3. Estructura del Monorepo

```text
/
├── mobile/                        # App en Expo (React Native + TS)
│   ├── app/                       # Rutas (Expo Router)
│   │   ├── (auth)/                # Login, Register, Onboarding
│   │   ├── (tabs)/                # Navegación principal del nicho
│   │   └── paywall.tsx            # Pantalla de suscripción (RevenueCat)
│   ├── src/
│   │   ├── core/                  # [REUTILIZABLE] No modificar por nicho
│   │   │   ├── api/               # Cliente Axios, interceptores JWT, refresh
│   │   │   ├── auth/              # Store de sesión, hooks de auth
│   │   │   ├── billing/           # Wrapper de RevenueCat (useSubscription)
│   │   │   ├── notifications/     # Registro de Expo Push Token
│   │   │   └── ui/                # Botones, Inputs, Modals, Layouts base
│   │   └── features/              # [NICHO] Lógica y pantallas de la app actual
│   │       └── <domain_name>/     # Ej: budgets, workouts, pets
│   └── app.config.ts              # Configuración dinámica por env (bundleId, nombre)
│
├── backend/                       # API REST en Go
│   ├── cmd/api/main.go            # Entrypoint, inyección de dependencias
│   ├── migrations/                # Archivos .up.sql y .down.sql (golang-migrate)
│   └── internal/
│       ├── platform/              # [REUTILIZABLE] Infraestructura transversal
│       │   ├── config/            # Carga y validación de variables de entorno
│       │   ├── database/          # Pool de conexiones PostgreSQL
│       │   ├── logger/            # Logging estructurado (slog / zap)
│       │   ├── middleware/        # Auth JWT, Recovery, CORS, Rate Limit
│       │   ├── billing/           # Handler de Webhooks de RevenueCat
│       │   └── push/              # Cliente para enviar Expo Push Notifications
│       ├── core/                  # [REUTILIZABLE] Dominios base
│       │   ├── auth/              # Registro, Login, Refresh Token, OAuth
│       │   └── users/             # Perfil, device tokens, estado Pro
│       └── modules/               # [NICHO] Módulos de negocio de la app actual
│           └── <domain_name>/     # handler.go, service.go, repository.go, model.go
│
└── docker-compose.yml             # PostgreSQL + Backend Go