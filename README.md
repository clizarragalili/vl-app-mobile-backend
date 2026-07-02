# VLApp — Go + Gin + PostgreSQL

Backend API con arquitectura modular inspirada en **NestJS**, observabilidad con **Prometheus + Grafana** y documentación **Swagger**.

## Stack

| Componente    | Tecnología              |
|---------------|-------------------------|
| Lenguaje      | Go 1.22                 |
| Framework     | Gin                     |
| Base de datos | PostgreSQL 16           |
| Métricas      | Prometheus              |
| Dashboards    | Grafana                 |
| Docs API      | Swagger (swaggo)        |
| Contenedores  | Docker Compose          |
| Hot reload    | Air (air-verse)         |

## Estructura del proyecto (estilo NestJS)

```
VLAppProyect/
├── cmd/api/                    # Entry point (main.go)
├── internal/
│   ├── app/                    # AppModule — módulo raíz
│   ├── config/                 # ConfigModule — variables de entorno
│   ├── common/
│   │   ├── database/           # Provider de PostgreSQL
│   │   ├── dto/                # DTOs compartidos
│   │   ├── middleware/         # Interceptors (logger, prometheus, recovery)
│   │   └── module/             # Interface Module
│   └── modules/
│       ├── health/             # HealthModule
│       │   ├── health.module.go
│       │   ├── health.controller.go
│       │   └── health.service.go
│       └── user/               # UserModule (ejemplo CRUD)
│           ├── user.module.go
│           ├── user.controller.go
│           ├── user.service.go
│           ├── user.repository.go
│           ├── user.entity.go
│           └── user.dto.go
├── docs/                       # Swagger generado
├── deploy/
│   ├── prometheus/
│   └── grafana/
├── docker-compose.yml
├── Dockerfile
└── Dockerfile.dev
```

### Equivalencias NestJS → Go

| NestJS              | Go (este proyecto)        |
|---------------------|---------------------------|
| `@Module()`         | `*.module.go`             |
| `@Controller()`     | `*.controller.go`         |
| `@Injectable()`     | `*.service.go`            |
| `@InjectRepository` | `*.repository.go`         |
| DTO / Entity        | `*.dto.go` / `*.entity.go`|
| `AppModule`         | `internal/app/app.go`     |
| Interceptors        | `common/middleware/`      |
| ConfigModule        | `internal/config/`        |

## Requisitos

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (recomendado)
- Go 1.22+ (opcional, para desarrollo local)

## Inicio rápido

```bash
# 1. Copiar variables de entorno
cp .env.example .env

# 2. Levantar todos los servicios
docker compose up -d --build

# 3. Verificar que la API responde
curl http://localhost:8080/api/v1/health
```

## Desarrollo en tiempo real (hot reload)

La API usa **[Air](https://github.com/air-verse/air)** para recompilar y reiniciar automáticamente al guardar archivos `.go`.

```bash
# Solo API + PostgreSQL (logs en consola, ideal para desarrollo)
make dev

# O stack completo en background
make up
make logs   # ver recargas de Air en vivo
```

Al editar cualquier archivo Go, verás en los logs algo como:

```
building...
running...
```

**Nota Windows + Docker:** `.air.toml` usa `poll = true` para detectar cambios de archivos correctamente desde volúmenes montados.

### Desarrollo local sin Docker (requiere Go 1.22+)

```bash
go install github.com/air-verse/air@latest
air -c .air.toml
```

## Servicios disponibles

| Servicio   | URL                              | Credenciales      |
|------------|----------------------------------|-------------------|
| API        | http://localhost:8080            | —                 |
| Swagger UI | http://localhost:8080/swagger/index.html | —     |
| Métricas   | http://localhost:8080/metrics    | —                 |
| Prometheus | http://localhost:9090            | —                 |
| Grafana    | http://localhost:3000            | admin / admin     |
| PostgreSQL | localhost:5432                   | vlapp / vlapp_secret |

## Endpoints de ejemplo

```bash
# Health check
GET /api/v1/health

# CRUD usuarios
GET    /api/v1/users
GET    /api/v1/users/{id}
POST   /api/v1/users
PUT    /api/v1/users/{id}
DELETE /api/v1/users/{id}
```

### Crear un usuario

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","name":"Test User"}'
```

## Observabilidad

### Prometheus

La API expone métricas en `/metrics`:

- `http_requests_total` — contador de requests por método, ruta y status
- `http_request_duration_seconds` — histograma de latencia

### Grafana

Al iniciar con Docker Compose, Grafana ya tiene:

- Datasource de Prometheus configurado
- Dashboard **VLApp API Overview** con requests/s, latencia p95 y errores 5xx

## Generar documentación Swagger

```bash
# Con Docker (no requiere Go instalado localmente)
make swagger

# O con Go local
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
```

## Agregar un nuevo módulo

1. Crear carpeta en `internal/modules/<nombre>/`
2. Implementar: `*.module.go`, `*.controller.go`, `*.service.go`, `*.repository.go`
3. Registrar en `internal/app/app.go`:

```go
modules: []module.Module{
    health.NewModule(db),
    user.NewModule(db),
    miModulo.NewModule(db),
},
```

## Desarrollo local (sin Docker para la API)

```bash
cp .env.example .env
# Ajustar DB_HOST=localhost

# Solo base de datos + observabilidad
docker compose up -d postgres prometheus grafana

go mod tidy
go install github.com/air-verse/air@latest
air -c .air.toml
```

## Comandos útiles

```bash
make dev      # API + DB con hot reload (Air)
make up       # Levantar stack completo
make down     # Detener servicios
make logs     # Ver logs de la API
make swagger  # Regenerar docs Swagger
make test     # Ejecutar tests
```
