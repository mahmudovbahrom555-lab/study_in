# MaMu Learn — карта проекта для AI-ассистента

Читать первым. Здесь — как проект устроен **сейчас** (декабрь 2026) и где что
лежит. Подробные правила кода — `docs/conventions.md`; решения и их причины —
`DECISIONS.md`. Старые `AI_CONTEXT.md`, `PROGRESS.md`, `docs/DEPLOY-CONTABO.md`
писались в октябре и местами устарели: при расхождении верен код и этот файл.

## Продукт в двух словах

Приложение для репетиторов и языковых центров Узбекистана: группы, домашние
задания, тесты (6 видов вопросов: один верный, несколько верных, впишите ответ,
пропуски, порядок, пары), карточки слов, журнал, посещаемость, расписание,
родители, серия дней и очки ученика. Роли: `teacher`, `student`,
`parent`. Языки интерфейса: русский и английский (`intl_ru.arb`, `intl_en.arb`).

Работает: сайт `mamu.education`, API `api.mamu.education/api/v1`, Android в
Google Play (закрытое тестирование). Сайт и тестовый APK обновляются при каждой
выкладке; версия в Play отстаёт до следующего выпуска.

## Правила владельца

- Отвечать по-русски. PR открывает ассистент, **мержит только владелец**.
- Ключи, пароли, коды из `.env` никогда не печатать и не коммитить.
- Новое, чего не покажет старая версия приложения из Play, — за флагом (ниже).
- Перед новым — довести начатое; не оставлять мёртвый код.

## Бэкенд (`backend/`, Go)

```
cmd/api/                 точка входа
internal/domain/         сущности и ошибки (domain.ErrNotFound, NewError(code, msg, kind))
internal/features/<имя>/ фича: handler.go (HTTP) · service.go (логика) ·
                         repository.go (интерфейсы, что фиче нужно) · dto.go · *_test.go
internal/infrastructure/ реализации: postgres/ (все SQL), redis, minio (SeaweedFS S3),
                         openai, telegram, fcm, sms, queue (Asynq)
internal/server/server.go  сборка всего: создаёт репозитории и сервисы,
                         связывает их (WithX/SetX), регистрирует маршруты
internal/config/         переменные окружения
migrations/              0000NN_*.up/down.sql — применяются сами при старте API
```

- Фича зависит от интерфейсов, объявленных у себя (`repository.go`), а не от
  чужих пакетов. Связи между фичами — маленький интерфейс + `WithX(...)` в
  `server.go`. Пример: `XPAwarder` в quizzes/flashcards/assignments реализует
  `ai.Service.AwardXP`.
- Необязательная зависимость: поле `nil` = функция выключена (`if s.xp != nil`).
- Фоновая запись, сбой которой не должен ломать запрос, — не `_ =`, а
  `slog.WarnContext(...)` (в пакете ai — `warnIf`). Проглатывать ошибку можно
  только там, где её последствия безвредны, и это сказано в комментарии.
- Время «по дню» — по Ташкенту: в SQL `tashkentToday`
  (`postgres/ai_repository.go`), в Go — `time.LoadLocation("Asia/Tashkent")`.
- Тесты сервисов — на памяти (`memRepo`, `mock*`). Порядок map в Go случаен:
  сортировать или сравнивать без порядка, иначе тест «мигает».
- Сложный SQL проверять на настоящем Postgres: временная база `tmp_*` в
  контейнере `repetapp-postgres`, затем `DROP DATABASE`.
- JSONB-параметр передавать строкой, не `[]byte`.

## Флаги функций

`APP_FEATURES` в `.env.prod` на сервере → `GET /api/v1/app-config` →
`Feature.*` в `flutter_app/lib/core/remote_config/remote_config.dart`.

| флаг | что включает |
|---|---|
| `quizzes` | тесты |
| `quiz_kinds` | вопросы «несколько верных», «впишите ответ» |
| `quiz_kinds_v2` | пропуски, порядок, пары; мгновенная проверка; аудио |
| `flashcards` | карточки слов |
| `reports` | отчёты |
| `ai_quizzes` | черновик теста от AI (нужен ключ OpenAI; лимит в месяц) |

Включать флаг — после того как версия приложения, которая умеет это
показывать, одобрена в Play.

## Приложение (`flutter_app/`, Flutter 3.38.9)

```
lib/core/        network (Dio, dioProvider: база /api/v1), router (go_router),
                 remote_config (флаги), localization (ARB → l10n), storage (Hive), theme, widgets
lib/features/<имя>/
  data/          <имя>_api.dart (HTTP) · *_repository_impl.dart · models/ (DTO, fromJson)
  domain/        entities/ · repositories/ (абстракции)
  presentation/  pages/ · providers/ (Riverpod) · widgets/
```

- Пути в `*_api.dart` — относительно `/api/v1`; маршруты модуля AI на сервере
  под `/ai/...` (раньше это путали — были 404).
- Riverpod: провайдер `autoDispose` нужно `watch`-ить с первого кадра, иначе он
  освобождается посреди `await` (так ломался старт теста, #62).
- Очки ученика: после действия, дающего очки (тест, карточки, ДЗ), —
  `ref.invalidate(gamificationProvider)`.
- Переводы: новые ключи **дописывать в конец** `intl_ru.arb` и `intl_en.arb`, не
  переформатируя файл (иначе конфликты между PR); затем `flutter gen-l10n`.

## Проверки перед PR (как в CI)

```
cd backend     && gofmt -l internal && go vet ./... && go test ./...
cd flutter_app && dart format lib/ && flutter analyze && flutter test
```
CI (`.github/workflows/`): `backend-ci.yml` (golangci-lint, тесты с -race,
сборка), `flutter-ci.yml` (формат только `lib/`, analyze, test).

**Перед выпуском в Play — сквозные тесты** (`docs/testing/e2e-plan.md`):
`e2e/run.sh` — свой сервер на этом компьютере (Postgres/Redis в Docker, API из
исходников, вход кодом 111111; прод не трогается), данные `e2e/seed.py`, 4
сценария Maestro на эмуляторе `mamu-e2e`. Сборка для эмулятора —
`flutter-build.yml` с `api_url=http://10.0.2.2:8080/api/v1`. Кнопки, которые
трогает тест, — `Semantics(container: true, identifier: 'экран.элемент')`; если на
одном месте по очереди разные кнопки — у каждой свой `key`.

## Выкладка

1. Владелец мержит PR в `main`.
2. `flutter-build.yml` (запуск вручную) собирает сайт и тестовый APK.
3. На сервере: `git pull` и `docker compose -f docker-compose.prod.yml
   --env-file .env.prod up -d --build api` — миграции применятся при старте.
4. Сайт (`flutter_app/build/web`) и APK (`downloads/mamu-learn-test.apk`)
   копируются на сервер; Caddy (`deploy/Caddyfile`) их раздаёт.
5. Проверить на проде: `/api/v1/health`, `/api/v1/app-config`, саму функцию.

Выпуск в Play: поднять `version:` в `pubspec.yaml`, запустить `play-release.yml`
(подписанный AAB, номер сборки = номер запуска), загрузить в закрытый трек.

## Очередь

Что делать дальше и в каком порядке — `docs/QUEUE.md` (согласовано с
владельцем). Не начинать новое, пока в работе три задачи.

## Незаконченное — знать, чтобы не «чинить» по ошибке

- Чат класса: сервер готов, рассылки по WebSocket и экрана в приложении нет
  (`chat.WithPublisher` пока не вызывается — так задумано, см. `server.go`).
- Модуль AI (`features/ai`) построен шире, чем используется: часть эндпоинтов
  без экранов в приложении. Включается флагом `ai_quizzes` и ключом OpenAI.
- Серверные маршруты `/ai/me/acceptance-rate` и `/ai/me/generation-stats` есть,
  экранов для них пока нет.
