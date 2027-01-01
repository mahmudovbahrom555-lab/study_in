# MaMu Learn — приложение для репетиторов и учебных центров

Репетитор ведёт группы, а ученик с его помощью идёт к своей цели (экзамен,
уровень языка); родитель видит результаты ребёнка. Android (Google Play,
закрытое тестирование), веб-версия на [mamu.education](https://mamu.education).
Интерфейс на русском, узбекском и английском.

## Что умеет

| Кто | Что |
|---|---|
| Репетитор | группы и приглашение ссылкой, кодом или QR (ученик по ссылке входит сразу, с пробным периодом); расписание и онлайн-урок; посещаемость; домашние задания с проверкой; тесты (несколько видов вопросов, черновик от ИИ); живой тест на уроке; карточки слов; видеокурсы; оценки; новости группы |
| Ученик | задания и тесты, карточки с интервальным повторением, свой словарь, курсы, серия дней, оценки |
| Родитель | аккаунт для ребёнка младше 13 (без своего телефона), согласие на вступление ребёнка в группу, оценки и посещаемость |

Уведомления — в приложении, push (Firebase) и в Telegram.

Часть функций включается флагами на сервере (`APP_FEATURES` →
`GET /api/v1/app-config`), чтобы новое не ломало старые версии приложения из
Play. Список флагов и что они включают — в [CLAUDE.md](CLAUDE.md#флаги-функций).
Сейчас на проде выключены отчёты (`reports`).

## Стек

| Слой | Технологии |
|---|---|
| Сервер | Go 1.26, chi, sqlx + pgx, golang-migrate (на проде миграции применяются при старте API) |
| Хранилища | PostgreSQL 16 (pgvector), Redis 7, S3-хранилище файлов (локально MinIO, на проде SeaweedFS), подписанные ссылки |
| Очередь | Asynq: SMS, push, повторы |
| Приложение | Flutter 3.38, Riverpod, go_router, Dio |
| Вход | SMS-код (Eskiz), Google |
| Прод | Docker Compose на VPS, Caddy (HTTPS, сайт, APK), резервные копии базы |

## Запуск для разработки

```bash
docker compose up -d                  # Postgres, Redis, MinIO
cp backend/.env.example backend/.env  # заполнить
cd backend && make migrate-up && make dev
```

Приложение: `cd flutter_app && flutter run --dart-define=API_URL=http://localhost:8080/api/v1`.

Сквозные тесты на своём компьютере (прод не трогается, вход кодом 111111):
`e2e/stack.sh up`, затем `e2e/run.sh` — см. [docs/testing/e2e-plan.md](docs/testing/e2e-plan.md).

## Проверки (как в CI)

```bash
cd backend     && gofmt -l internal && go vet ./... && go test ./...
cd flutter_app && dart format lib/ && flutter analyze && flutter test
```

## Где что

```
backend/
  cmd/api/               точка входа
  internal/features/     модули: auth, groups, assignments, quizzes, live, flashcards,
                         courses, dictionary, grades, attendance, lessons, parents,
                         notifications, ai, feed, files, complaints, account, …
  internal/infrastructure/  postgres, redis, S3, queue, fcm, sms, telegram, openai, …
  migrations/            up + down
flutter_app/lib/
  core/                  сеть, роутер, тема, переводы, флаги, push
  features/              экраны по тем же модулям
deploy/                  Caddyfile, страницы политики и удаления аккаунта
docs/                    очередь задач, дизайн функций, выпуск в Play, исследования
e2e/                     сквозные тесты (Maestro) и локальный сервер
```

Правила работы с кодом, выкладка и выпуск в Play — в [CLAUDE.md](CLAUDE.md);
очередь задач — [docs/QUEUE.md](docs/QUEUE.md).
