#!/bin/bash
# Сервер для сквозных тестов на этом компьютере — никогда не прод.
#   e2e/stack.sh up            — Postgres и Redis в Docker (свои контейнеры e2e-*,
#                                данные в памяти — база с нуля), API из исходников
#   e2e/stack.sh down          — остановить всё и удалить данные
#   e2e/stack.sh reset-limits  — сбросить ограничение частоты входа (Redis)
#
# API запускается из пустой папки e2e/.run: конфиг ищет .env в текущей папке и
# рядом, а backend/.env разработчика может содержать настоящие ключи (Telegram,
# OpenAI) — тестовый сервер не должен их видеть. Вход — dev-кодом 111111.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
E2E="$ROOT/e2e"
RUN="$E2E/.run"
# Свои имена и порты: не задеть локальную базу разработки (repetapp-*).
PG_PORT=55432
REDIS_PORT=56379

stop_db() {
  docker rm -f e2e-postgres e2e-redis >/dev/null 2>&1 || true
}

stop_api() {
  if [ -f "$RUN/api.pid" ]; then
    kill "$(cat "$RUN/api.pid")" 2>/dev/null || true
    rm -f "$RUN/api.pid"
  fi
}

case "${1:-}" in
  up)
    stop_api
    stop_db
    docker run -d --name e2e-postgres -p "$PG_PORT:5432" --tmpfs /var/lib/postgresql/data \
      -e POSTGRES_USER=e2e -e POSTGRES_PASSWORD=e2e -e POSTGRES_DB=mamu pgvector/pgvector:pg16 >/dev/null
    docker run -d --name e2e-redis -p "$REDIS_PORT:6379" redis:7-alpine >/dev/null
    until docker exec e2e-postgres pg_isready -U e2e -d mamu -q; do sleep 1; done
    mkdir -p "$RUN"
    ln -sfn "$ROOT/backend/migrations" "$RUN/migrations"
    (cd "$ROOT/backend" && go build -o "$RUN/api" ./cmd/api)
    (
      cd "$RUN"
      env -i PATH="$PATH" HOME="$HOME" \
        SERVER_ENV=development SERVER_PORT=8080 AUTO_MIGRATE=true \
        DATABASE_URL="postgres://e2e:e2e@localhost:$PG_PORT/mamu?sslmode=disable" \
        REDIS_ADDR="localhost:$REDIS_PORT" \
        JWT_ACCESS_SECRET="$(openssl rand -hex 32)" JWT_REFRESH_SECRET="$(openssl rand -hex 32)" \
        SMS_PROVIDER=mock SMS_DEV_CODE=111111 \
        APP_FEATURES=quizzes,quiz_kinds,quiz_kinds_v2,flashcards,quiz_timer,live_quiz,courses,dictionary \
        nohup ./api > api.log 2>&1 &
      echo $! > api.pid
    )
    for _ in $(seq 1 60); do
      curl -sf http://localhost:8080/api/v1/health >/dev/null && { echo "e2e stack up"; exit 0; }
      sleep 1
    done
    tail -30 "$RUN/api.log"
    echo "api did not become healthy" >&2; exit 1 ;;
  down)
    stop_api
    stop_db ;;
  reset-limits)
    docker exec e2e-redis redis-cli FLUSHDB >/dev/null ;;
  *)
    echo "usage: $0 up|down|reset-limits" >&2; exit 2 ;;
esac
