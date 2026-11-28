# Деплой: GitHub + Render + Neon

Рекомендуемая бесплатная схема:

```text
GitHub repository
  └─ Render Web Service (Docker: React + Go, один URL)
       └─ Neon PostgreSQL
```

Почему так: бесплатный Render Web Service подходит для демонстрации, но его собственная бесплатная PostgreSQL истекает через 30 дней. У Neon Free база не имеет такого 30-дневного срока. Актуальные ограничения обязательно проверьте перед созданием ресурсов: [Render Free](https://render.com/docs/free), [Neon Free Plan](https://neon.com/pricing).

## 1. Публикация в GitHub

Если remote уже настроен:

```bash
git status
git add .
git commit -m "feat: add React frontend, admin panel and deployment"
git push origin HEAD
```

Для нового репозитория:

```bash
git init
git branch -M main
git remote add origin https://github.com/USERNAME/task-management-system.git
git add .
git commit -m "feat: initial full-stack release"
git push -u origin main
```

Не добавляйте `.env`: он уже исключён через `.gitignore`. После push вкладка Actions запустит backend tests, frontend build и Docker build из `.github/workflows/ci.yml`.

## 2. Бесплатная PostgreSQL в Neon

1. Откройте [Neon Console](https://console.neon.tech/) и войдите через GitHub/email.
2. Создайте проект, например `taskflow`; регион выбирайте ближайший к будущему Render-сервису.
3. В `Connect` выберите базу и скопируйте connection string.
4. Строка должна выглядеть примерно так:

   ```text
   postgresql://USER:PASSWORD@HOST/DBNAME?sslmode=require
   ```

5. Сохраните её как секрет; не вставляйте в GitHub и не коммитьте.

Создавать таблицы вручную не нужно: при первом старте Go применит файлы `migrations/*.sql`.

## 3. Деплой Render через Blueprint

В корне уже лежит `render.yaml`, а Dockerfile собирает React и Go в один образ.

1. Откройте [Render Dashboard](https://dashboard.render.com/).
2. Нажмите **New → Blueprint**.
3. Подключите GitHub и выберите репозиторий.
4. Render прочитает `render.yaml` и попросит значения переменных с `sync: false`:

   | Переменная | Значение |
   |---|---|
   | `DATABASE_URL` | connection string из Neon |
   | `BOOTSTRAP_ADMIN_EMAIL` | ваш email администратора |
   | `BOOTSTRAP_ADMIN_PASSWORD` | новый сложный пароль, минимум 8 символов |

5. `JWT_SECRET` Render сгенерирует сам. `AUTO_MIGRATE` и `STATIC_DIR` уже заданы.
6. Нажмите **Apply/Deploy Blueprint** и дождитесь `Live`.
7. Откройте URL вида `https://taskflow-app-xxxx.onrender.com`.
8. Проверьте `https://.../health`: ожидается `{"status":"ok"}`.
9. Войдите с bootstrap email/password.

После успешного входа можно удалить **обе** переменные `BOOTSTRAP_ADMIN_EMAIL` и `BOOTSTRAP_ADMIN_PASSWORD` из Render Environment и сделать redeploy: аккаунт уже находится в PostgreSQL. Не удаляйте только пароль при оставленном email — сервер воспримет это как неполную bootstrap-конфигурацию. Если обе переменные оставить, повторный старт не создаёт дубликат.

## 4. Ручной деплой Render без Blueprint

1. **New → Web Service → Git Provider**.
2. Выберите репозиторий и runtime **Docker**.
3. Plan: **Free**.
4. Health Check Path: `/health`.
5. Добавьте переменные:

   ```text
   DATABASE_URL=<Neon connection string>
   JWT_SECRET=<openssl rand -base64 48>
   AUTO_MIGRATE=true
   STATIC_DIR=/app/frontend/dist
   BOOTSTRAP_COMPANY_NAME=Main Company
   BOOTSTRAP_ADMIN_EMAIL=<your email>
   BOOTSTRAP_ADMIN_PASSWORD=<strong password>
   ```

6. Нажмите **Create Web Service**.

Render автоматически задаёт `PORT`; Go читает его и слушает `0.0.0.0:<PORT>`.

## 5. Обновления

По умолчанию Render пересобирает сервис после push в подключённую ветку:

```bash
git add .
git commit -m "fix: describe change"
git push
```

Миграции применятся перед запуском HTTP-сервера. Не изменяйте уже применённые SQL-файлы; добавляйте новый файл с большим номером, например `00007_add_task_tags.sql`.

## Ограничения бесплатного варианта

- Render Free засыпает после 15 минут без входящего трафика; первый запрос после сна может занять около минуты.
- Бесплатные сервисы предназначены для demo/hobby, без SLA.
- Render предоставляет 750 free instance hours на workspace в месяц; лимиты могут измениться.
- Файловая система Render эфемерная, поэтому постоянные данные должны находиться в PostgreSQL.
- Бесплатная Render PostgreSQL истекает через 30 дней — поэтому в этом гайде используется Neon.
- На дату обновления гайда Neon Free предоставляет 1 GB на проект и ограниченный compute; сверяйте [текущие условия](https://neon.com/pricing).

## Альтернативы

- **Frontend отдельно:** Cloudflare Pages/Vercel + Render API. Тогда задайте `VITE_API_URL` на этапе сборки и `ALLOWED_ORIGINS` на API. Это сложнее и для текущего проекта не даёт преимуществ.
- **Всё на платном Render:** Web Service + Render PostgreSQL; проще сеть и поддержка, но после trial/Free потребует оплату.
- **VPS:** Docker Compose на сервере, reverse proxy Caddy/Nginx и TLS. Подходит, если нужен постоянный uptime.

## Чек-лист после деплоя

- `/health` возвращает 200;
- вход администратора работает;
- в админке создаётся manager/employee;
- manager создаёт задачу и назначает сотрудника;
- employee видит только свои задачи и меняет только статус;
- обновление страницы на `/` не даёт 404;
- секреты отсутствуют в репозитории и логах.
