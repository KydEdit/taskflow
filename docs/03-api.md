# HTTP API

Базовый URL локально: `http://localhost:8080`. Формат — JSON. Защищённые маршруты требуют:

```http
Authorization: Bearer <JWT>
```

## Системный маршрут

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/health` | Проверка доступности сервера |

## Авторизация и пользователи

| Метод | Путь | Доступ | Описание |
|---|---|---|---|
| `POST` | `/users/register` | public | Регистрация сотрудника |
| `POST` | `/users/login` | public | Получение JWT |
| `GET` | `/users/me` | auth | Текущий профиль |
| `GET` | `/users` | admin, manager | Пользователи компании |

Вход:

```bash
curl -X POST http://localhost:8080/users/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"strong-password"}'
```

Регистрация:

```json
{
  "email": "employee@example.com",
  "password": "at-least-8-characters",
  "company_id": 1
}
```

## Задачи

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/tasks` | Список доступных задач |
| `GET` | `/tasks/{id}` | Одна доступная задача |
| `POST` | `/tasks` | Создать, только admin/manager |
| `PUT` | `/tasks/{id}` | Изменить; employee меняет только статус своей задачи |
| `DELETE` | `/tasks/{id}` | Удалить, только admin/manager |

Тело создания/полного изменения:

```json
{
  "title": "Подготовить релиз",
  "description": "Проверить changelog и production build",
  "assigned_to": 3,
  "status": "todo",
  "priority": "high",
  "deadline": "2026-12-15T12:00:00Z"
}
```

Статусы: `todo`, `in_progress`, `done`, `cancelled`. Приоритеты: `low`, `medium`, `high`, `critical`. `deadline` можно передать как `null`.

## Админка

Все маршруты требуют роль `admin`.

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/admin/stats` | Количество пользователей/ролей/задач |
| `POST` | `/admin/users` | Создать пользователя с выбранной ролью |
| `PATCH` | `/admin/users/{id}/role` | Изменить роль |
| `DELETE` | `/admin/users/{id}` | Удалить пользователя |

Создание пользователя:

```json
{
  "email": "manager@example.com",
  "password": "temporary-password",
  "role": "manager"
}
```

Защита от ошибок: нельзя удалить собственный аккаунт или убрать роль у последнего администратора компании.

## Коды ответов

- `200/201/204` — успех;
- `400` — неверные данные;
- `401` — JWT отсутствует/истёк/неверен;
- `403` — роли недостаточно;
- `404` — объект не найден или недоступен;
- `409` — конфликт email или ограничение администратора;
- `500` — внутренняя ошибка.
