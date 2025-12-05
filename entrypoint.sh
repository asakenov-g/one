#!/bin/sh

# Ждём доступность PostgreSQL
echo "Waiting for PostgreSQL..."
while ! pg_isready -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" >/dev/null 2>&1; do
  sleep 1
done
echo "PostgreSQL is ready"

# Применяем миграции Goose
echo "Running migrations..."
goose -dir migrations postgres "user=${POSTGRES_USER} password=${POSTGRES_PASSWORD} host=${POSTGRES_HOST} dbname=${POSTGRES_DB} sslmode=disable" up

# Запускаем Air для live reload
echo "Starting Air..."
exec air
