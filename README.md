# ToDo

Учебный ToDo-сервис: регистрация, задачи с заметками, разделение на `auth` и `tasks` и отдельный `notifier` поверх событий. Хранилища - Postgres, MongoDB и Redis, брокер - NATS JetStream. Всё поднимается одной командой.

Проект собирался по этапам: сначала монолит, потом распил на два сервиса за gateway, затем консьюмер уведомлений и воркер дедлайнов. Сейчас в репозитории финальное состояние - все три этапа.

## Архитектура

```
                  ┌──────────┐
   client ──────▶│  traefik │  :80, маршрутизация по префиксу пути
                  └────┬─────┘
             /api/auth │ │ /api/tasks, /api/notes
                  ┌────v─┐ └──▶┌───────┐
                  │ auth │◀────│ tasks │   tasks валидирует токен у auth по gRPC
                  └──┬───┘gRPC  └──┬────┘
                     │             │ публикует события
               Postgres       Postgres + Mongo + Redis ──▶ NATS ──▶ notifier
               (auth_db)         (tasks_db / notes)              (+ watcher дедлайнов)
```

- **auth** - учётные данные и токены, своя БД `auth_db`. Отдаёт HTTP (register/
  login/refresh/logout/me, админский users/{id}) и gRPC `ValidateToken`.
- **tasks** - задачи (Postgres `tasks_db`) и заметки (Mongo). Один бинарь, два
  режима через `MODE`: HTTP API (`APP`) и воркер дедлайнов (`DEADLINE_WATCHER`).
- **notifier** - слушает события задач из NATS и пишет уведомления в лог.
- **traefik** - единая точка входа, маршрутизирует по префиксу и срезает `/api`.

## Запуск

```bash
cp .env.example .env.local        # и поменяйте JWT_SECRET
make up                           # = cd deployment && docker compose up -d
```

Миграции применяются автоматически при старте (сервисы ждут завершения мигратора). Вручную - `make migrate service=auth` / `make migrate service=tasks`.

API доступно через gateway на `http://localhost`. Метрики и логи - в Grafana на `http://localhost:3000` (анонимный вход, дашборд заводится сам): на дашборде RED-графики и панель логов, рядом - Explore по Loki. Сырые метрики - Prometheus на `http://localhost:9090`. Юнит-тесты - `make test`, интеграционные на testcontainers (поднимают Postgres/Mongo/Redis в Docker) - `make test-integration`.

## Переменные окружения

Общие значения лежат в `.env.local` (пример - `.env.example`). Привязка к БД и режим задаются в `deployment/docker-compose.yaml`.

| Переменная | Назначение |
|------------|------------|
| `HTTP_PORT` | порт HTTP-сервера |
| `POSTGRES_DSN` | строка подключения к своей БД сервиса |
| `MONGO_URI` / `REDIS_ADDR` / `NATS_URL` | адреса хранилищ и брокера |
| `JWT_SECRET` / `JWT_EXPIRATION` | подпись и время жизни access-токена |
| `CACHE_TTL` | TTL кеша (список задач, профиль) |
| `AUTH_ENDPOINT` | gRPC-адрес auth для tasks |
| `MODE` | режим tasks: `APP` или `DEADLINE_WATCHER` |
| `DEADLINE_WATCHER_*` | окно дедлайна и интервал проверки |
| `LOG_LEVEL` / `LOG_FORMAT` | уровень и формат логов |

## API

Все пути - снаружи, через gateway. Защищённые требуют `Authorization: Bearer <token>`.

| Метод | Путь | Доступ |
|-------|------|--------|
| POST | `/api/auth/register` | публичный |
| POST | `/api/auth/login` | публичный |
| POST | `/api/auth/refresh` | публичный |
| GET | `/api/auth/me` | по токену |
| POST | `/api/auth/logout` | по токену |
| GET | `/api/auth/users/{id}` | только админ |
| GET | `/api/tasks` | по токену (фильтр по статусу, пагинация) |
| POST | `/api/tasks` | по токену |
| GET | `/api/tasks/{id}` | по токену (вместе с заметками) |
| PATCH | `/api/tasks/{id}` | по токену |
| DELETE | `/api/tasks/{id}` | по токену |
| POST | `/api/tasks/{id}/notes` | по токену |
| GET | `/api/tasks/{id}/notes` | по токену |
| DELETE | `/api/notes/{noteId}` | по токену |

У каждого сервиса свои `/healthz` (liveness) и `/readyz` (readiness, пингует зависимости и отдаёт `503` с тем, что отвалилось).

Готовая коллекция запросов - в `Test/` (Bruno/opencollection). Минимальный happy-path:

```bash curl -X POST localhost/api/auth/register -d '{"name":"alice","email":"a@b.c","password":"secret123"}'
TOKEN=$(curl -s -X POST localhost/api/auth/login -d '{"email":"a@b.c","password":"secret123"}' | jq -r .access_token)
curl -X POST localhost/api/tasks -H "Authorization: Bearer $TOKEN" -d '{"title":"buy milk"}'
```

## Решения и обоснования

**Почему NATS.** Из предложенных брокеров я выбрал NATS JetStream. Он лёгкий в эксплуатации - один контейнер - и при этом закрывает нужное: персистентность потока и дедуп по message id. Kafka тоже подошла бы, но она требует больше ресурсов. RabbitMQ тоже подошел бы, но я не люблю когда брокер умнее меня (шутка, но не совсем - в этом проекте от брокера я жду просто доставки сообщений, а не сложные механизмы маршрутизации.)

**Почему gRPC между сервисами.** `tasks` валидирует токен у `auth` через gRPC `ValidateToken`. Контракт строго типизирован и кодогенерится, а валидация - это горячий путь, для которого gRPC уместнее, чем гонять JSON по HTTP. Секрет JWT остаётся только в `auth`.

**Gateway и неймспейсы.** Снаружи всё ходит через traefik, который маршрутизирует по префиксу пути и срезает `/api`. Я сознательно неймспейсю по сервису
(`/api/auth/*`, `/api/tasks/*`) - это отклонение от плоских `/api/register` из ТЗ, но оно даёт чистую маршрутизацию по префиксу: добавление эндпоинта не требует правок в gateway.

**Кеш и инвалидация.** Кешируется два чтения. Список задач - в Redis, с инвалидацией через версию ключа пользователя (любое изменение задач инкрементит версию, старые ключи протухают сами). Профиль (`/me`) - read-through кеш с TTL; отдельного пути обновления профиля пока нет, поэтому инвалидация только по TTL.

**404 vs 403.** На чужие задачи и заметки я отдаю `404`, а не `403` - чтобы не подтверждать существование чужих ресурсов. `403` остаётся для ролевого доступа:
не-админ на `/api/auth/users/{id}` получает именно `403`, потому что эндпоинт существует, а прав не хватает.

**Метрики.** Каждый сервис отдаёт `/metrics` в формате Prometheus, тот их скрейпит по pull-модели. На HTTP висит middleware с RED-метриками (rate/errors/duration по сервису, методу и chi-роуту - именно паттерну `/tasks/{id}`, а не конкретному id, чтобы не плодить кардинальность), на gRPC `ValidateToken` - аналогичный интерсептор. Отдельно считаю попадания и промахи кеша - hit ratio видно на дашборде. Поверх HTTP меряю и фоновую работу: воркер дедлайнов отдаёт длительность тика, число обработанных задач и отправленных событий; notifier - счётчик прочитанных из NATS сообщений (ok/error) и лаг обработки (от штампа события до его чтения). Пул pgx публикует свои `Stat()` как gauge'ы (total/acquired/idle/max), а goroutines, GC, heap и FD приходят даром от стандартных коллекторов client_golang. Grafana с датасорсами и дашбордом заводится из файлов в репозитории, так что после `make up` всё уже на месте.

**Логи.** Сервисы в Docker пишут структурный JSON (slog), Promtail тейлит их по docker-сокету и шлёт в Loki. В Grafana логи лежат рядом с метриками: на дашборде это таблица с фиксированными колонками (`time`, `service`, `level`, `status`, `method`, `path`, `msg`, `error`) и дропдауном по сервису - `| json` раскладывает строку на поля прямо в колонки. Для свободного поиска рядом Explore с LogQL: например, `500`-е по конкретному сервису ловятся, не вылезая из браузера.

**Graceful shutdown.** Сигнал ловится в `main` (`signal.NotifyContext`), дальше `run.Group` гоняет компоненты (HTTP, gRPC, воркеры) на одном контексте: первый завершившийся гасит остальных. HTTP дренажится с таймаутом, gRPC - через `GracefulStop`, пулы закрываются после. Повторный сигнал завершает процесс немедленно.

## Стек

chi (роутер), pgx (Postgres), mongo-driver, go-redis, nats.go/jetstream, golang-jwt, caarlos0/env (конфиг), goose (миграции), bcrypt (пароли), prometheus/client_golang + Grafana (метрики), Loki + Promtail (логи), uber/mock (моки в тестах), traefik (gateway).

## Что не успел / что бы улучшил

- Назначение админа - пока только руками в БД (`UPDATE credentials SET is_admin =
  true WHERE email = ...`); бутстрап-эндпоинта/сидов нет.
- Тесты - юниты на бизнес-логику (usecase, домен, jwt, воркер, ролевой гейт) и
  интеграционные на testcontainers (репозитории Postgres/Mongo и кеш в Redis).
  Не хватает e2e через gateway.
- Обновление профиля с явной инвалидацией кеша (сейчас профиль read-only, живёт
  на TTL).
- Доставка событий - at-least-once с дедупом; полноценный transactional outbox
  для событий из API-хендлеров не делал.
