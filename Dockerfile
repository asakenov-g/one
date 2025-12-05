# ================================
# Stage 1: Builder
# ================================
FROM golang:1.25-alpine AS builder

# Устанавливаем зависимости для сборки
RUN apk add --no-cache git bash curl

WORKDIR /app

# Копируем go.mod и go.sum (они должны быть)
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь проект
COPY . .

# Собираем бинарь для production
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o one ./cmd/app

# ================================
# Stage 2: Production
# ================================
FROM alpine:latest AS prod

# Минимальные пакеты для работы бинаря
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Копируем бинарь из builder
COPY --from=builder /app/one .

# Не запускаем от root
USER nobody

EXPOSE 8080

ENTRYPOINT ["./one"]

# ================================
# Stage 3: Development
# ================================
FROM golang:1.25-alpine AS dev

# Устанавливаем dev инструменты
RUN apk add --no-cache git bash curl postgresql-client

WORKDIR /app

# Копируем все файлы из builder
COPY --from=builder /app ./

# Устанавливаем Air для live reload
RUN go install github.com/air-verse/air@latest

# Устанавливаем Goose для миграций PostgreSQL
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

# Добавляем бинарь в PATH
ENV PATH=$PATH:/go/bin

# Копируем entrypoint скрипт
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# ENTRYPOINT запускается при старте контейнера
ENTRYPOINT ["/entrypoint.sh"]

CMD []

EXPOSE 8080

