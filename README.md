# Boilerplate API con Go

Este proyecto es un boilerplate para una API REST implementada en Go, siguiendo los principios de Arquitectura Limpia y Domain-Driven Design (DDD).

## Características

- **Arquitectura Limpia con DDD**: Separación clara de responsabilidades en capas (dominio, aplicación, adaptadores, infraestructura)
- **Alto rendimiento**: Diseñado para máxima eficiencia y escalabilidad
- **PostgreSQL**: Soporte para base de datos relacional PostgreSQL
- **Redis**: Implementación de cache y gestión de tokens
- **Middleware**: Incluye rate limiting, autenticación mediante JWT
- **Tareas asíncronas**: Sistema de colas con Asynq para procesamiento en background
- **Inyección de dependencias**: Gestión y organización de dependencias
- **Trazabilidad**: Logging estructurado y gestión de errores

## Estructura del proyecto

```
.
├── cmd                  # Puntos de entrada de la aplicación
│   └── api              # Comando principal para iniciar la API
├── internal             # Código privado de la aplicación
│   ├── domain           # Capa de dominio (reglas de negocio)
│   │   ├── entities     # Entidades de dominio
│   │   ├── repositories # Interfaces de repositorios
│   │   ├── services     # Servicios de dominio
│   │   └── valueobjects # Objetos de valor
│   ├── application      # Capa de aplicación (casos de uso)
│   │   ├── dtos         # Objetos de transferencia de datos
│   │   ├── ports        # Puertos de la aplicación
│   │   └── usecases     # Casos de uso
│   ├── adapters         # Adaptadores para interfaces externas
│   │   ├── controllers  # Controladores HTTP
│   │   ├── middleware   # Middleware HTTP
│   │   ├── presenters   # Presentadores
│   │   └── repositories # Implementaciones de repositorios
│   └── infrastructure   # Capa de infraestructura
│       ├── cache        # Implementación de cache (Redis)
│       ├── config       # Configuración de la aplicación
│       ├── database     # Conexión a base de datos
│       ├── di           # Inyección de dependencias
│       ├── queue        # Sistema de colas
│       └── server       # Servidor HTTP
├── migrations           # Migraciones de base de datos
├── pkg                  # Bibliotecas públicas
└── scripts              # Scripts de utilidad
```

## Requisitos

- Go 1.20 o superior
- PostgreSQL
- Redis

## Configuración

1. Copia el archivo `app.env.example` a `app.env` y configura las variables de entorno:

```bash
cp app.env.example app.env
```

2. Edita el archivo `app.env` con tus configuraciones

## Ejecución

Para iniciar la aplicación:

```bash
go run cmd/api/main.go
```

## Migraciones

Para aplicar las migraciones de la base de datos:

```bash
# Instalar migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Aplicar migraciones
migrate -path migrations -database "postgresql://user:password@localhost:5432/dbname?sslmode=disable" up
```

## Desarrollo

### Añadir nuevas entidades

1. Crea la entidad en `internal/domain/entities`
2. Define la interfaz del repositorio en `internal/domain/repositories`
3. Implementa el repositorio en `internal/adapters/repositories`
4. Crea los DTOs en `internal/application/dtos`
5. Define los casos de uso en `internal/application/usecases`
6. Implementa el controlador en `internal/adapters/controllers`
7. Registra las rutas en `internal/infrastructure/server/routes.go`

## Licencia

MIT
