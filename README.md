# TaskFlow

Корпоративная система управления задачами: React-фронтенд, Go API, PostgreSQL, JWT-авторизация, роли и собственная административная панель.

## Возможности

- роли `admin`, `manager`, `employee` с проверкой прав на сервере;
- регистрация и вход по JWT, пароли хранятся как bcrypt-хеши;
- канбан задач, приоритеты, сроки, исполнители и статусы;
- изоляция данных по компаниям;
- админка пользователей: создание аккаунтов, смена ролей, удаление;
- автоматические SQL-миграции, Docker-сборка и CI;
- единый production URL: Go раздаёт собранный React и API.

## Быстрый запуск

Нужен Docker Desktop или Docker Engine:

```bash
docker compose up --build
```

Откройте <http://localhost:8080> или <https://taskflow-app-0mrc.onrender.com/> и войдите:

```text
admin@taskflow.local
Admin123!
```

Эти данные предназначены только для локального Docker Compose. В production задайте собственный пароль через секреты хостинга.

## Документация

- [Установка и локальный запуск](docs/01-local-setup.md)
- [Архитектура и роли](docs/02-architecture.md)
- [API](docs/03-api.md)
- [Деплой на GitHub + Render + Neon](docs/04-deployment.md)
- [Эксплуатация и безопасность](docs/05-operations.md)
- [Деплой на Railway](docs/06-railway-deployment.md)

## Проверки

```bash
go test ./cmd/... ./internal/...
go vet ./cmd/... ./internal/...
cd frontend && npm ci && npm run build
```
