Шаг 1 — Инициализация проекта — go mod init, структура cmd/app, internal, pkg, migrations, mongo-init, seed/*.

Шаг 2 — Добавление внешней зависимости и создание go.sum — прописать импорт (например Mongo драйвер) и go mod tidy/go get.

Шаг 3 — Dockerfile (multi-stage) для prod/dev — builder → prod (минимальный бинарь) → dev (Air, goose, pg client), путь сборки ./cmd/app.

Шаг 4 — Исправление путей и инструментов — поправить go build ./cmd/app, заменить установку Air на go install github.com/air-verse/air@latest, добавить ENV PATH=$PATH:/go/bin.

Шаг 5 — .air.toml (конфиг для live-reload) — указать cmd и bin — go build -o tmp/main ./cmd/app, bin = "tmp/main".

Шаг 6 — EntryPoint для dev — entrypoint.sh: ждать БД (pg_isready), запускать goose миграции, затем exec air.

Шаг 7 — docker-compose для dev — сервисы: app (target: dev, volume .:/app), db (postgres), mongo (mongo), опционально mongo-express.

Шаг 8 — Сборка образов для dev/prod — docker build -t one:dev --target dev . и docker build -t one:prod --target prod ..

Шаг 9 — Поднятие стека — docker-compose up -d --build (или docker-compose up -d если образы уже собраны).

Шаг 10 — Проверка логов и состояния — docker-compose logs -f app / docker logs one-mongo / docker ps.

Шаг 11 — Миграции PostgreSQL (goose) — держим migrations/ (создание таблиц) и seed/pgsql-seed/ (seed); сначала migrations up, потом seed.

Шаг 12 — Seed PostgreSQL вручную — goose -dir seed/pgsql-seed ... up или psql -f seed/... (вручную по файлу).

Шаг 13 — Инициализация MongoDB (prod/init .js) — one/mongo-init/*.js монтируется в /docker-entrypoint-initdb.d и выполняется только при первом старте с пустым volume.

Шаг 14 — Seed MongoDB для dev через Go — seed/mongo-seed/001_seed_users.go и т.п.; запуск внутри контейнера: docker exec -it one-dev go run seed/mongo-seed/001_seed_users.go.

Шаг 16 — Mongo GUI (mongo-express) и базовая аутентификация
