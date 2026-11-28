# Установка и локальный запуск

## Вариант A: Docker Compose

Это основной и самый короткий путь. Нужен Docker Desktop (macOS/Windows) или Docker Engine + Compose plugin (Linux).

```bash
git clone https://github.com/KydEdit/task-management-system.git
cd task-management-system
docker compose up --build
```

После успешного старта:

- приложение: <http://localhost:8080>;
- health check: <http://localhost:8080/health>;
- PostgreSQL: `localhost:5432`;
- локальный администратор: `admin@taskflow.local` / `Admin123!`.

Остановка:

```bash
docker compose down
```

Остановка с удалением локальной БД (все данные будут потеряны):

```bash
docker compose down -v
```

## Вариант B: запуск без Docker

### 1. Зависимости

- Go 1.25 или новее;
- Node.js 22 LTS или новее и npm;
- PostgreSQL 14 или новее;
- Git.

Проверка:

```bash
go version
node --version
npm --version
psql --version
```

### 2. Создание базы

```bash
createdb taskflow
```

Для PostgreSQL с отдельным пользователем:

```sql
CREATE USER taskflow WITH PASSWORD 'replace-me';
CREATE DATABASE taskflow OWNER taskflow;
```

### 3. Конфигурация API

```bash
cp .env.example .env
```

Минимальный `.env`:

```dotenv
DATABASE_URL=postgres://taskflow:replace-me@localhost:5432/taskflow?sslmode=disable
JWT_SECRET=generate-a-long-random-secret-here
PORT=8080
ALLOWED_ORIGINS=http://localhost:5173
AUTO_MIGRATE=true
BOOTSTRAP_COMPANY_NAME=My Company
BOOTSTRAP_ADMIN_EMAIL=admin@example.com
BOOTSTRAP_ADMIN_PASSWORD=use-a-strong-password
```

Секрет можно сгенерировать командой:

```bash
openssl rand -base64 48
```

При первом старте API автоматически применит SQL из `migrations/` и создаст администратора, если заданы обе переменные `BOOTSTRAP_ADMIN_EMAIL` и `BOOTSTRAP_ADMIN_PASSWORD`. Повторный старт не дублирует аккаунт.

### 4. API

```bash
go mod download
go run ./cmd
```

### 5. React в dev-режиме

Во втором терминале:

```bash
cd frontend
npm ci
npm run dev
```

Откройте <http://localhost:5173>. Vite проксирует `/users`, `/tasks`, `/admin` и `/health` на `localhost:8080`.

## Production-сборка локально

```bash
cd frontend
npm ci
npm run build
cd ..

STATIC_DIR=frontend/dist go run ./cmd
```

Теперь UI и API доступны на одном адресе <http://localhost:8080>.

## Тесты

```bash
go test ./cmd/... ./internal/...
go vet ./cmd/... ./internal/...
cd frontend && npm run build
```

`go test ./...` не рекомендуется: некоторые npm-пакеты внутри `frontend/node_modules` содержат собственные `.go`-файлы и попадают в рекурсивный поиск Go.

## Частые проблемы

### `connection refused` к PostgreSQL

Проверьте, что сервер запущен, порт и логин в `DATABASE_URL` верны. Для Docker дождитесь статуса `healthy` у контейнера `db`.

### `invalid token`

Удалите ключ `taskflow_token` из Local Storage браузера и войдите снова. Старые токены перестают работать после смены `JWT_SECRET`.

### CORS в dev-режиме

Добавьте точный origin фронтенда в `ALLOWED_ORIGINS`, несколько адресов разделяйте запятыми. В production React и API работают с одного origin, поэтому CORS обычно не нужен.
