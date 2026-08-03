# TaskManager API

REST API сервис для управления задачами в командах. Проект закрывает ТЗ: регистрация и JWT-аутентификация, ролевая модель команд, задачи с историей изменений, комментарии, отчеты на сложных SQL-запросах, Redis-кеширование, rate limiting, circuit breaker для email-мока, graceful shutdown, Prometheus-метрики, Docker Compose и миграции через go-migrate.

## Стек

- Go
- Gin
- MySQL
- Redis
- Docker и Docker Compose
- go-migrate
- GoMock
- testcontainers
- Prometheus metrics
- Swagger

## Быстрый запуск

Требования для Linux:

- Go 1.26+
- Docker Engine
- Docker Compose v2
- make
- curl

Запуск всей связки:

```bash
docker compose up --build
```

По умолчанию приложение доступно на `http://localhost:8080`.

Проверка healthcheck:

```bash
curl http://localhost:8080/api/v1/health
```

Если порт `8080` занят:

```bash
HTTP_PORT=18080 docker compose up --build
curl http://localhost:18080/api/v1/health
```

Остановить контейнеры:

```bash
docker compose down
```

Остановить контейнеры и удалить volumes:

```bash
docker compose down -v
```

## Docker Compose

Compose поднимает четыре сервиса:

- `mysql` - основная база данных.
- `redis` - кеш списка задач и очередь уведомлений.
- `migrate` - отдельный контейнер для применения SQL-миграций через go-migrate.
- `app` - API-сервис.

Миграции применяются не кодом приложения, а отдельным контейнером `migrate` перед стартом `app`.

Проверка статуса:

```bash
docker compose ps
docker compose logs -f
```

## Конфигурация

Приложение читает конфигурацию через Viper из YAML и ENV.

Файлы:

- `config/local.yml` - базовая локальная конфигурация.
- `.env` - переменные для Docker Compose и Makefile.

Основные переменные для Compose:

```text
ENV=local
HTTP_PORT=8080
HTTP_ACCESS_LOG=false
MYSQL_DATABASE=taskmanager
MYSQL_USER=taskmanager
MYSQL_PASSWORD=taskmanager
REDIS_DB=0
JWT_SECRET=change-me
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW_SECONDS=60
EMAIL_ENABLED=true
GIN_MODE=release
LOG_LEVEL=-3
```

`LOG_LEVEL` задается числом:

- `-4` - debug
- `-3` - info
- `-2` - warn
- `-1` - error

## Миграции

Миграции лежат в `migrations/mysql`.

Текущие файлы:

- `000001_users_table` - пользователи.
- `000002_team_table` - команды.
- `000003_team_members_table` - участники команд и роли.
- `000004_tasks_table` - задачи.
- `000005_task_history_table` - история изменений задач.
- `000006_task_comments_table` - комментарии.
- `000007_refresh_tokens_table` - refresh tokens.
- `000008_add_optimization_indexes` - индексы для оптимизации.

Локальный запуск go-migrate:

```bash
make migrate-up
make migrate-version
make migrate-down STEPS=1
```

Параметры по умолчанию берутся из `.env`:

```text
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=taskmanager
MYSQL_PASSWORD=taskmanager
MYSQL_DB=taskmanager
```

Переопределение:

```bash
MYSQL_USER=root MYSQL_PASSWORD=root MYSQL_DB=taskmanager make migrate-up
```

## Структура базы данных

Основные таблицы:

- `users` - пользователи.
- `teams` - команды.
- `team_members` - связь пользователь-команда, роль `owner/admin/member`.
- `tasks` - задачи команды.
- `task_history` - аудит изменений задач.
- `task_comments` - комментарии к задачам.
- `refresh_tokens` - refresh tokens.

Основные связи:

- `teams.created_by -> users.id`
- `team_members.user_id -> users.id`
- `team_members.team_id -> teams.id`
- `team_members.invited_by -> users.id`
- `tasks.assignee_id -> users.id`
- `tasks.team_id -> teams.id`
- `tasks.created_by -> users.id`
- `task_history.task_id -> tasks.id`
- `task_history.changed_by -> users.id`
- `task_comments.task_id -> tasks.id`
- `task_comments.user_id -> users.id`
- `refresh_tokens.user_id -> users.id`

Индексы созданы в миграциях для:

- поиска пользователей по username/email;
- списка команд пользователя;
- фильтрации задач по команде, статусу и исполнителю;
- отчетов по выполненным задачам за 7 дней;
- топа создателей задач за месяц;
- истории и комментариев задачи;
- активных refresh tokens.

## API

Публичные endpoints:

- `GET /api/v1/health`
- `POST /api/v1/register`
- `POST /api/v1/login`
- `POST /api/v1/refresh`
- `POST /api/v1/logout`
- `GET /api/v1/metrics`
- `GET /api/v1/swagger/index.html`

Приватные endpoints требуют заголовок:

```text
Authorization: Bearer <access_token>
```

Команды:

- `POST /api/v1/teams` - создать команду, текущий пользователь становится `owner`.
- `GET /api/v1/teams` - список команд пользователя.
- `GET /api/v1/teams/:id` - получить команду.
- `POST /api/v1/teams/:id/invite` - пригласить пользователя, доступно только `owner/admin`.

Задачи:

- `POST /api/v1/tasks` - создать задачу, доступно только участнику команды.
- `GET /api/v1/tasks?team_id=1&status=todo&assignee_id=5&limit=20&offset=0` - список задач с фильтрацией и пагинацией.
- `GET /api/v1/tasks/:id` - получить задачу.
- `PUT /api/v1/tasks/:id` - обновить задачу с проверкой прав.
- `GET /api/v1/tasks/:id/history` - история изменений задачи.

Комментарии:

- `POST /api/v1/tasks/:id/comments`
- `GET /api/v1/tasks/:id/comments`

Отчеты:

- `GET /api/v1/reports/team-stats`
- `GET /api/v1/reports/top-task-creators`
- `GET /api/v1/reports/invalid-assignees`

## Swagger

Swagger UI доступен после запуска приложения:

```text
http://localhost:8080/api/v1/swagger/index.html
```

Обновить документацию:

```bash
make swagger
```

В Swagger добавлена схема `BearerAuth`, поэтому для приватных методов можно передать заголовок:

```text
Authorization: Bearer <access_token>
```

## Примеры запросов

Регистрация:

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username":"john","email":"john@example.com","password":"secret12"}'
```

Логин:

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"john","password":"secret12"}'
```

Обновление токенов:

```bash
curl -X POST http://localhost:8080/api/v1/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

Создание команды:

```bash
curl -X POST http://localhost:8080/api/v1/teams \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"name":"Core","description":"Main team"}'
```

Приглашение участника:

```bash
curl -X POST http://localhost:8080/api/v1/teams/1/invite \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"user_id":2,"role":"member"}'
```

Создание задачи:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"team_id":1,"title":"Ship API","description":"Finish backend","priority":"high","assignee_id":2}'
```

Обновление задачи:

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"title":"Ship API","description":"Finish backend and tests","status":"done","priority":"high","assignee_id":2}'
```

Список задач:

```bash
curl "http://localhost:8080/api/v1/tasks?team_id=1&status=todo&limit=20&offset=0" \
  -H "Authorization: Bearer <access_token>"
```

Комментарий к задаче:

```bash
curl -X POST http://localhost:8080/api/v1/tasks/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"body":"Deployment checklist is ready"}'
```

## Сложные SQL-запросы

ТЗ требует три сложных запроса, они реализованы в `internal/storage/mysql/report_repository.go`.

`GET /api/v1/reports/team-stats`:

- `LEFT JOIN` для `teams`, `team_members`, `tasks`;
- агрегация количества участников;
- агрегация количества задач в статусе `done` за последние 7 дней.

`GET /api/v1/reports/top-task-creators`:

- подзапрос;
- оконная функция `DENSE_RANK() OVER (PARTITION BY team_id ...)`;
- топ-3 пользователя по количеству созданных задач в каждой команде за месяц.

`GET /api/v1/reports/invalid-assignees`:

- поиск задач, где `assignee_id` не состоит в команде задачи;
- используется `LEFT JOIN` по `team_members` и проверка `tm.user_id IS NULL`.

## Оптимизация

Redis:

- кешируется список задач команды;
- TTL кеша настраивается через `REDIS_TEAM_TASKS_TTL_SECONDS`;
- кеш сбрасывается при создании и обновлении задач;
- очередь уведомлений хранится в Redis.

MySQL:

- connection pooling настроен в `internal/storage/mysql/connection.go`;
- используются `MaxOpenConns` и `MaxIdleConns`;
- пагинация списка задач выполняется на уровне БД через `LIMIT/OFFSET`;
- индексы определены в SQL-миграциях.

Rate limiting:

- включается через конфиг;
- по умолчанию 100 запросов в минуту;
- ключ строится по пользователю при валидном access token, иначе по IP.

## Тесты

Unit-тесты:

```bash
make test
```

Интеграционные тесты MySQL через testcontainers:

```bash
make test-integration
```

Интеграционные тесты вынесены под build tag `integration`, поэтому `make test` не поднимает Docker-контейнеры.

В текущем состоянии проверяются ключевые слои:

- `internal/http-server/handlers`
- `internal/http-server/middleware`
- `internal/lib/auth`
- `internal/lib/circuitbreaker`
- `internal/services`
- `internal/storage/mysql` через testcontainers

## Наблюдаемость и устойчивость

Prometheus:

- `GET /api/v1/metrics`;
- количество HTTP-запросов;
- количество ошибок;
- время ответа.

Graceful shutdown:

- приложение останавливает HTTP-сервер по системному сигналу;
- останавливает фоновый notification processor;
- закрывает MySQL и Redis.

Circuit breaker:

- используется для email-мока приглашений;
- после серии ошибок временно открывает circuit и не дергает внешний sender.

## Makefile

Makefile рассчитан на Linux-окружение.

Основные команды:

- `make help`
- `make test`
- `make test-integration`
- `make swagger`
- `make migrate-up`
- `make migrate-down STEPS=1`
- `make migrate-force VERSION=1`
- `make migrate-version`
- `make migrate-create NAME=create_table_name`

## Сверка с ТЗ

- Go, MySQL, Redis, Docker Compose, Git - используются.
- REST API для регистрации, логина, команд, задач, истории и комментариев - реализован.
- Ролевая модель `owner/admin/member` - реализована.
- История изменений задач - пишется при обновлении задачи.
- Сложные SQL-запросы - реализованы отдельными report endpoints.
- Redis-кеш списка задач с TTL - реализован.
- Индексы MySQL - созданы в миграциях.
- Connection pooling - настроен.
- Пагинация на уровне БД - реализована через `LIMIT/OFFSET`.
- Unit-тесты бизнес-логики - есть.
- Интеграционные тесты MySQL на testcontainers - есть.
- Circuit breaker email-мока - реализован.
- Rate limiting - реализован.
- Graceful shutdown - реализован.
- Prometheus metrics - реализованы.
- YAML/ENV-конфигурация - реализована.
