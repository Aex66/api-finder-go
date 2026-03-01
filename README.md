# API Finder - Backend en Go

Backend básico en Golang con servidor HTTP.

## Requisitos

- [Go 1.21+](https://go.dev/dl/)

## Ejecutar

```bash
go run main.go
```

El servidor queda en **http://localhost:8080**.

## Endpoints

| Ruta      | Descripción        |
|-----------|--------------------|
| `GET /`   | Mensaje de bienvenida (JSON) |
| `GET /health` | Health check (JSON) |
| `GET /getserver` | Devuelve un job id de Roblox en **plain text** para que los bots hagan hop. Servidores ordenados por jugadores (más llenos primero, sin full). |

### `/getserver` – Sistema de pool de servidores

Pensado para abastecer a miles de bots que hacen server hop. La API obtiene servidores de Roblox (con proxies para evitar rate limit), los mantiene en un pool ordenado por población, los refresca en background y elimina los vencidos.

**Variables de entorno:**

| Variable | Obligatorio | Descripción |
|----------|-------------|-------------|
| `PLACE_ID` | Sí | ID del place/juego de Roblox. |
| `PROXIES` | No | Lista de proxies (URLs separadas por coma o nueva línea). Ej: `http://user:pass@host:port` o `http://host:port`. Sin proxies hay rate limit rápido. |
| `GETSERVER_WORKERS` | No | Número de workers que refrescan el pool (default 1; con proxies conviene ≈ número de proxies). |
| `GETSERVER_INTERVAL_SEC` | No | Segundos entre cada fetch por worker (default 45). |
| `PORT` | No | Puerto HTTP (default 8080). |

## Estructura sugerida para crecer

```
api-finder-go/
├── main.go          # Punto de entrada
├── go.mod
├── cmd/             # Opcional: múltiples ejecutables
├── internal/        # Lógica interna (handlers, servicios, repos)
├── pkg/             # Código reutilizable
└── config/          # Configuración
```

## Comandos útiles

```bash
go build              # Compilar
go test ./...         # Tests
go mod tidy           # Limpiar dependencias
```
