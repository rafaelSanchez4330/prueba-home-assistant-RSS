# ETAPA 1: Builder
FROM golang:1.24-alpine AS builder

# Configurar el directorio de trabajo
WORKDIR /app

# Copiar dependencias (si hay)
COPY go.mod ./
# Si tienes go.sum, descomenta la siguiente línea y modifica la de arriba:
# COPY go.mod go.sum ./
# RUN go mod download

# Copiar el código fuente
COPY . .

# Compilar de forma estática
RUN CGO_ENABLED=0 GOOS=linux go build -o /thermostat-sim ./main.go

# ETAPA 2: Producción
FROM alpine:latest

WORKDIR /app

# Copiar los assets estáticos del frontend
COPY --from=builder /app/static /app/static

# Copiar el binario
COPY --from=builder /thermostat-sim /app/thermostat-sim

# Exponer el puerto
EXPOSE 8080

# Ejecutar
ENTRYPOINT ["/app/thermostat-sim"]
