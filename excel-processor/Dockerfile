FROM golang:1.22-alpine AS builder

WORKDIR /app

# Устанавливаем зависимости для компиляции
RUN apk add --no-cache git curl

# Копируем файлы зависимостей
COPY go.mod go.sum ./
# Allow the container to download the toolchain specified by go.mod (go 1.24.5)
ENV GOTOOLCHAIN=auto
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -ldflags="-s -w" -o excel-processor ./cmd/api

# Финальный образ
FROM alpine:3.18

WORKDIR /app

# Устанавливаем зависимости для runtime
RUN apk add --no-cache ca-certificates curl

# Копируем бинарник из builder
COPY --from=builder /app/excel-processor .
COPY --from=builder /app/migrations ./migrations

# Копируем .env при наличии (не обязателен в проде, но полезен для dev)
# Он может быть смонтирован поверх на runtime через docker-compose env_file
COPY .env .  

# Создаем директории для хранения файлов
RUN mkdir -p storage/uploads storage/temp

# Добавляем healthcheck
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/tables || exit 1

# Открываем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./excel-processor"]