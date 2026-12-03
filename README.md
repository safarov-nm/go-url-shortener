## URL SHORTENER SERVICE — СЕРВИС СОКРАЩЕНИЯ ССЫЛОК
**Высокопроизводительный REST API сервис для сокращения ссылок на Go** — использует паттерн кэширования Cache-Aside, асинхронную аналитику переходов и контейнеризацию через Docker Compose

---

## ОПИСАНИЕ ПРОЕКТА
Сервис обеспечивает быстрое создание коротких алиасов для длинных URL и мгновенное перенаправление пользователей:

- **Слоистая архитектура (Clean Architecture):** чёткое разделение ответственности на уровни `handler`, `service` и `repository` через интерфейсы;
- **Кэширование (Cache-Aside):** быстрый редирект из оперативной памяти через **Redis** (TTL 24 часа) с автоматическим фоллбэком в **PostgreSQL** при промахе кэша;
- **Асинхронная аналитика:** подсчёт количества переходов по ссылке выполняется в отдельной горутине без блокировки и замедления HTTP-редиректа;
- **Надёжность и защита:** криптостойкая генерация кодов (`crypto/rand`) с обработкой коллизий (retry-механизм), строгая валидация URL, ограничение размера входящего тела запроса (`4 KB`) и **Graceful Shutdown**;
- **Наблюдаемость и тесты:** структурированное JSON-логирование (`log/slog`) и юнит-тесты бизнес-логики с использованием моков (`go test`).

---

## СТЕК ТЕХНОЛОГИЙ
- **Язык:** Go 1.23 (`chi/v5`, `pgx/v5`, `go-redis/v9`)
- **База данных:** PostgreSQL 16
- **Кэш:** Redis 7
- **Инфраструктура:** Docker, Docker Compose
- **Тестирование:** стандартный пакет `testing` + моки репозиториев

---

## БЫСТРЫЙ СТАРТ

#### 1. Клонирование репозитория:
```sh
git clone https://github.com/safarov-nm/go-url-shortener.git
cd go-url-shortener
```

#### 2. Сборка и запуск контейнеров:
```sh
docker compose up --build
```
*(**Важно: убедитесь, что у Вас установлен Docker.** И ещё. При сборке автоматически запускаются юнит-тесты `go test ./...`, применяются SQL-миграции PostgreSQL и поднимается API на порту `8080`)*

#### 3. Остановка сервисов:
```sh
# Остановка контейнеров
docker compose down

# Остановка с полной очисткой данных БД
docker compose down -v
```

---

## API ЭНДПОИНТЫ

| Метод | Путь | Описание |
| :--- | :--- | :--- |
| **`GET`** | `/health` | Проверка работоспособности сервиса (Healthcheck) |
| **`POST`** | `/api/links` | Создание новой короткой ссылки |
| **`GET`** | `/{code}` | Редирект (`302 Found`) на исходный URL |
| **`GET`** | `/api/links/{code}/stats` | Получение статистики переходов по короткому коду |

---

## ПРИМЕРЫ РАБОТЫ С API

#### 1. Создание короткой ссылки (`POST /api/links`)

**Windows (PowerShell):**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/links" `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"url":"https://yandex.ru"}'
```

**Linux / macOS (curl):**
```sh
curl -X POST http://localhost:8080/api/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://yandex.ru"}'
```

**Ответ (`201 Created`):**
```json
{
  "code": "8f14e45f",
  "url": "https://yandex.ru"
}
```

#### 2. Переход по короткой ссылке (`GET /{code}`)
Откройте в браузере `http://localhost:8080/8f14e45f` — сервис мгновенно перенаправит на исходный адрес (`HTTP 302`) и асинхронно увеличит счётчик кликов.

#### 3. Получение статистики переходов (`GET /api/links/{code}/stats`)

**Windows (PowerShell):**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/links/8f14e45f/stats"
```

**Linux / macOS (curl):**
```sh
curl http://localhost:8080/api/links/8f14e45f/stats
```

**Ответ (`200 OK`):**
```json
{
  "code": "8f14e45f",
  "url": "https://yandex.ru",
  "clicks": 3,
  "created_at": "2026-12-03T19:50:12Z"
}
```

---

## СТРУКТУРА ПРОЕКТА

```text
go-url-shortener/
├── cmd/
│   └── api/
│       └── main.go              # Точка входа, инициализация зависимостей и Graceful Shutdown
├── internal/
│   ├── handler/
│   │   └── link.go              # HTTP-обработчики, валидация запросов и формирование ответов
│   ├── service/
│   │   ├── link.go              # Бизнес-логика, генерация кодов, работа с кэшем и горутины
│   │   └── link_test.go         # Юнит-тесты бизнес-логики с моками хранилища и кэша
│   └── repository/
│       ├── postgres.go          # Работа с PostgreSQL (pgxpool)
│       └── redis.go             # Работа с Redis (go-redis)
├── migrations/
│   └── 001_init.sql             # SQL-схема таблицы links
├── Dockerfile                   # Многоэтапная сборка (multi-stage build)
└── docker-compose.yml           # Оркестрация API, PostgreSQL и Redis
```
