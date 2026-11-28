# Полный деплой TaskFlow на Railway

Этот вариант размещает весь проект в одном Railway Project:

```text
Railway Project
├── taskflow-app — Dockerfile: React + Go API, один публичный URL
└── Postgres     — база данных в приватной сети Railway
```

Отдельно публиковать React не нужно. Dockerfile сначала собирает Vite-приложение, затем Go API, после чего Go раздаёт собранный интерфейс и HTTP API с одного домена.

## 1. Что понадобится

- GitHub-репозиторий с проектом;
- аккаунт [Railway](https://railway.com/);
- доступ к репозиторию через Railway GitHub App;
- 10–20 минут на первый build;
- сложный пароль первого администратора.

Готовый репозиторий проекта: <https://github.com/hurr5/task-management-system>.

## 2. Стоимость Railway

Railway не следует считать безусловно бесплатным production-хостингом.

На дату обновления инструкции:

- новый аккаунт получает Free Trial: $5 кредитов на 30 дней;
- после trial тариф Free даёт $1 ресурсов в месяц;
- Free допускает до трёх сервисов в одном проекте, поэтому `taskflow-app` и `Postgres` помещаются;
- на Free доступны до 0.5 GB RAM на сервис и 0.5 GB volume storage;
- сервисы Free могут засыпать без трафика;
- Hobby стоит минимум $5 в месяц, причём эти $5 учитываются как включённое потребление.

Фактическая стоимость зависит от времени работы, RAM, CPU, объёма БД и трафика. Два постоянно активных сервиса могут превысить бесплатный $1. Перед деплоем проверьте [актуальные тарифы Railway](https://docs.railway.com/pricing) и установите usage limits/уведомления в Billing.

## 3. Подготовка репозитория

В корне уже находятся необходимые файлы:

- `Dockerfile` — production-сборка React + Go;
- `.dockerignore` — исключает локальные зависимости и секреты;
- `migrations/` — схема PostgreSQL;
- `/health` — endpoint для Railway healthcheck;
- `render.yaml` Railway не использует и его можно игнорировать.

Убедитесь, что последние изменения отправлены в GitHub:

```bash
git status
git push
```

Локально проверить тот же Docker-образ можно так:

```bash
docker compose up --build
```

Затем открыть <http://localhost:8080>.

## 4. Создание Railway Project

1. Откройте <https://railway.com/new> и войдите через GitHub.
2. Разрешите Railway GitHub App доступ к нужному репозиторию. Лучше выбрать **Only select repositories** и отметить только `task-management-system`.
3. Нажмите **New Project**.
4. Выберите **Empty Project**. Такой порядок позволяет сначала создать PostgreSQL, а затем связать приложение с готовой БД.
5. Переименуйте проект, например в `taskflow-production`.

Если использовать пункт **Deploy from GitHub repo** сразу, первый deploy может завершиться ошибкой из-за отсутствующих `DATABASE_URL` и `JWT_SECRET`. Это не повреждает проект: добавьте БД и переменные, затем нажмите Redeploy.

## 5. Добавление PostgreSQL

1. На Project Canvas нажмите **+ New** или `Cmd/Ctrl + K`.
2. Выберите **Database → Add PostgreSQL**.
3. Дождитесь, пока сервис `Postgres` перейдёт в состояние Active.
4. Откройте `Postgres → Variables` и убедитесь, что присутствуют:

   ```text
   DATABASE_URL
   PGHOST
   PGPORT
   PGUSER
   PGPASSWORD
   PGDATABASE
   ```

5. Не включайте Public Networking для базы без необходимости. Приложение будет обращаться к PostgreSQL по приватной сети Railway — это безопаснее и не создаёт внешний database egress.

Не создавайте таблицы вручную. При старте TaskFlow автоматически выполнит SQL-файлы из `migrations/` и заполнит `schema_migrations`.

## 6. Добавление приложения из GitHub

1. На том же Project Canvas нажмите **+ New → GitHub Repo**.
2. Выберите `hurr5/task-management-system` либо собственный форк.
3. Если Railway предложит **Deploy Now** или **Add Variables**, выберите **Add Variables**.
4. Назовите сервис `taskflow-app`.
5. Root Directory оставьте пустым: `Dockerfile` находится в корне.

Railway автоматически обнаружит `Dockerfile`. В build logs должна появиться запись о detected Dockerfile. Никакие Build Command и Start Command задавать не нужно: сборка и `CMD ["./taskflow"]` уже описаны в образе.

## 7. Переменные окружения

Откройте `taskflow-app → Variables`. Удобнее нажать **Raw Editor** и добавить значения по одному.

### Обязательные переменные

```dotenv
DATABASE_URL=${{Postgres.DATABASE_URL}}
JWT_SECRET=PASTE_A_LONG_RANDOM_SECRET
BOOTSTRAP_COMPANY_NAME=My Company
BOOTSTRAP_ADMIN_EMAIL=admin@example.com
BOOTSTRAP_ADMIN_PASSWORD=PASTE_A_STRONG_PASSWORD
AUTO_MIGRATE=true
STATIC_DIR=/app/frontend/dist
```

Важно: `Postgres` в `${{Postgres.DATABASE_URL}}` — это точное имя database service на Canvas. Если вы назвали его иначе, используйте новое имя, например `${{taskflow-db.DATABASE_URL}}`. Railway показывает доступные reference variables через autocomplete.

### Как сгенерировать JWT secret

В локальном терминале:

```bash
openssl rand -base64 48
```

Скопируйте результат в `JWT_SECRET`. Не используйте этот секрет во frontend-переменных `VITE_*` и не добавляйте его в Git.

### Первый администратор

- `BOOTSTRAP_ADMIN_EMAIL` — email для входа;
- `BOOTSTRAP_ADMIN_PASSWORD` — 8–72 символа, используйте уникальный сложный пароль;
- `BOOTSTRAP_COMPANY_NAME` — название первой компании.

Публичная регистрация создаёт только роль `employee`; первый `admin` появляется именно через bootstrap-переменные.

После первого успешного входа можно удалить **обе** переменные `BOOTSTRAP_ADMIN_EMAIL` и `BOOTSTRAP_ADMIN_PASSWORD` и сделать Redeploy. Сам пользователь останется в PostgreSQL. Нельзя удалить только пароль, оставив email: сервер завершится с ошибкой неполной bootstrap-конфигурации.

### Что задавать не нужно

- `PORT`: Railway внедряет его автоматически, а Go читает `PORT` из окружения;
- `ALLOWED_ORIGINS`: frontend и API открываются с одного домена;
- `VITE_API_URL`: запросы React используют тот же origin;
- отдельный connection string с публичным адресом PostgreSQL.

После добавления переменных Railway покажет staged changes. Нажмите **Deploy**.

## 8. Настройка deployment

Откройте `taskflow-app → Settings`.

### Source

- Repository: `hurr5/task-management-system` или ваш форк;
- Branch: `main`;
- Root Directory: пусто;
- Wait for CI: можно включить, если Railway должен ждать успешного GitHub Actions.

### Healthcheck

В разделе Deploy задайте:

```text
Healthcheck Path: /health
Healthcheck Timeout: 300
```

Railway использует автоматически внедрённый `PORT` и активирует новую версию только после ответа `2xx` от `/health`. Healthcheck выполняется во время deploy и не является постоянным uptime-monitoring.

### Restart policy

Для Free/Trial оставьте стандартный вариант:

```text
On Failure, maximum 10 retries
```

### Регион

В `Settings → Scale → Region` разместите приложение и PostgreSQL в одном регионе. Это уменьшает задержку и исключает лишний межрегиональный трафик.

## 9. Первый deploy

Откройте вкладку **Deployments** сервиса `taskflow-app` и следите за этапами:

1. Railway клонирует GitHub-репозиторий.
2. Docker собирает Vite frontend.
3. Docker собирает Go binary.
4. Контейнер подключается к PostgreSQL.
5. Применяются миграции `00001...00006`.
6. Создаётся bootstrap-компания и admin.
7. Сервер начинает слушать Railway `PORT`.
8. `/health` возвращает 200, deployment становится Active.

Нормальные строки application logs:

```text
server listening on :<railway-port>
```

Не публикуйте скриншоты Variables и database connection strings.

## 10. Публичный домен

По умолчанию сервис может не иметь публичного URL.

1. Откройте `taskflow-app → Settings`.
2. Найдите **Networking → Public Networking**.
3. Нажмите **Generate Domain**.
4. Railway выдаст адрес примерно такого вида:

   ```text
   https://taskflow-app-production-xxxx.up.railway.app
   ```

5. Проверьте:

   ```bash
   curl -i https://YOUR-DOMAIN.up.railway.app/health
   ```

Ожидаемый ответ:

```http
HTTP/2 200
content-type: application/json

{"status":"ok"}
```

Откройте корневой URL в браузере и войдите с `BOOTSTRAP_ADMIN_EMAIL` / `BOOTSTRAP_ADMIN_PASSWORD`.

Railway автоматически выпускает и обновляет TLS-сертификат для домена `.up.railway.app`.

## 11. Проверка ролей после публикации

1. Войдите как bootstrap admin.
2. Откройте **Админка**.
3. Создайте пользователя с ролью `manager`.
4. Создайте пользователя с ролью `employee`.
5. Войдите как manager и создайте задачу для employee.
6. Войдите как employee:
   - видны только назначенные ему задачи;
   - можно изменить статус;
   - нельзя создавать и удалять задачи;
   - админка недоступна.
7. Вернитесь как admin и проверьте статистику.

## 12. Автоматические обновления из GitHub

Для GitHub source Railway автоматически запускает новый build после push в подключённую ветку:

```bash
git add .
git commit -m "feat: describe change"
git push
```

Каждый старт безопасно проверяет `schema_migrations`: уже применённые миграции пропускаются. Для изменения схемы добавляйте новый файл, например:

```text
migrations/00007_add_task_tags.sql
```

Не редактируйте миграции, которые уже применялись в production.

## 13. Деплой через Railway CLI — альтернативный способ

Dashboard проще для первого запуска, но дальнейшие deploy можно выполнять из терминала.

### Установка

macOS:

```bash
brew install railway
```

Через npm:

```bash
npm install -g @railway/cli
```

### Вход и привязка проекта

```bash
railway login
cd task-management-system
railway link
```

Выберите существующий `taskflow-production`, environment `production` и service `taskflow-app`.

### Deploy текущей директории

```bash
railway up --service taskflow-app
```

Deploy без ожидания логов:

```bash
railway up --service taskflow-app --detach
```

GitHub autodeploy при этом можно продолжать использовать; не запускайте два deploy одновременно без необходимости.

## 14. Доступ к PostgreSQL

Для обычной работы внешний доступ базе не нужен. Чтобы открыть `psql`, установите Railway CLI и PostgreSQL client:

```bash
railway link
railway connect Postgres
```

Если публичный TCP proxy выключен, CLI создаст SSH tunnel автоматически. Для DBeaver/TablePlus:

```bash
railway connect Postgres --tunnel-only
```

Команда покажет временный локальный host/port и будет держать tunnel открытым до `Ctrl+C`.

## 15. Резервная копия

### Встроенный Railway backup

Откройте `Postgres → Backups` и настройте manual/daily/weekly/monthly backup. Backups используют дополнительное volume storage и могут тарифицироваться.

### Логический backup через pg_dump

Откройте tunnel:

```bash
railway connect Postgres --tunnel-only --port 55432
```

Во втором терминале используйте показанные Railway логин, пароль и имя базы:

```bash
PGPASSWORD='DATABASE_PASSWORD' pg_dump \
  --host=127.0.0.1 \
  --port=55432 \
  --username=DATABASE_USER \
  --dbname=DATABASE_NAME \
  --format=custom \
  --file=taskflow-$(date +%F).dump
```

Не коммитьте `.dump` и database credentials в Git.

## 16. Собственный домен

1. Откройте `taskflow-app → Settings → Networking`.
2. Нажмите **Custom Domain**.
3. Введите, например, `tasks.example.com`.
4. Добавьте в DNS указанные Railway записи `CNAME` и `TXT`.
5. Дождитесь статуса Active и выпуска TLS-сертификата.

API и frontend останутся на одном домене, поэтому изменять CORS и `VITE_API_URL` не требуется.

## 17. Диагностика

### `Environment variable DATABASE_URL is required but not set`

В `taskflow-app → Variables` нет reference variable. Добавьте:

```text
DATABASE_URL=${{Postgres.DATABASE_URL}}
```

Проверьте точное имя database service и нажмите Deploy staged changes.

### `database connection failed`

- PostgreSQL ещё запускается;
- reference variable указывает на неверное имя сервиса;
- приложение и БД находятся в разных environments;
- `DATABASE_URL` был скопирован как обычный текст с ошибкой.

Используйте reference variable, а не вручную скопированный public URL.

### `bootstrap admin failed: invalid bootstrap admin credentials`

- пароль короче 8 или длиннее 72 символов;
- email неверного формата;
- оставлен email, но удалён пароль.

Задайте обе bootstrap-переменные либо удалите обе.

### Build использует Railpack вместо Dockerfile

- Root Directory должен быть пустым;
- файл должен называться `Dockerfile` с заглавной `D`;
- Dockerfile должен находиться в корне выбранной source directory.

При необходимости добавьте service variable:

```text
RAILWAY_DOCKERFILE_PATH=Dockerfile
```

### `Application failed to respond` / 502

- откройте Deploy Logs;
- убедитесь, что есть `server listening on :...`;
- не задавайте фиксированный `PORT=8080` в Railway Variables;
- проверьте, что deployment Active;
- задайте healthcheck `/health`.

### Healthcheck timeout

- проверьте подключение к PostgreSQL и миграции в logs;
- проверьте `/health` и автоматически внедрённый `PORT`;
- оставьте timeout 300 секунд для первого Docker build/start;
- при необходимости временно увеличьте `RAILWAY_HEALTHCHECK_TIMEOUT_SEC`.

### Интерфейс открывается, но вход не работает

- проверьте точный bootstrap email;
- после смены `JWT_SECRET` старые токены недействительны — очистите `taskflow_token` в Local Storage;
- проверьте logs запроса `/users/login`;
- убедитесь, что admin создан в той же БД.

### Приложение быстро расходует кредит

- откройте Workspace/Project Billing и usage metrics;
- включите sleep/serverless для web service, если допустим cold start;
- уменьшите resource limits;
- не включайте внешний TCP proxy БД без необходимости;
- настройте usage alerts;
- для постоянного production рассмотрите Hobby или другой hosting/DB.

## 18. Security checklist

- [ ] GitHub App Railway имеет доступ только к нужному репозиторию.
- [ ] `JWT_SECRET` сгенерирован случайно и не хранится в Git.
- [ ] Admin использует уникальный сложный пароль.
- [ ] PostgreSQL не имеет Public Networking без необходимости.
- [ ] Variables с секретами sealed, если функция доступна на вашем плане.
- [ ] `/health` настроен как deployment healthcheck.
- [ ] Включены backups или регулярный `pg_dump`.
- [ ] Настроены usage alerts.
- [ ] Demo-пароль `Admin123!` из Docker Compose не используется.
- [ ] После bootstrap удалены одновременно email и password либо обе переменные сохранены.

## 19. Финальный чек-лист

- [ ] `Postgres` Active.
- [ ] `taskflow-app` собирается через Dockerfile.
- [ ] `DATABASE_URL` является `${{Postgres.DATABASE_URL}}`.
- [ ] `JWT_SECRET` задан.
- [ ] Bootstrap admin задан для первого старта.
- [ ] Миграции выполнены без ошибок.
- [ ] `/health` возвращает 200.
- [ ] Сгенерирован публичный `.up.railway.app` домен.
- [ ] Вход администратора работает.
- [ ] Админка создаёт manager и employee.
- [ ] Manager создаёт задачи, employee меняет статус.
- [ ] GitHub push запускает автоматический redeploy.
- [ ] Backup проверен восстановлением на тестовой базе.

## Официальные ссылки

- [Railway: deploy from GitHub и Dockerfile](https://docs.railway.com/services)
- [Railway Dockerfiles](https://docs.railway.com/builds/dockerfiles)
- [Railway PostgreSQL](https://docs.railway.com/databases/postgresql)
- [Reference variables](https://docs.railway.com/variables)
- [Healthchecks](https://docs.railway.com/deployments/healthchecks)
- [Public Networking и Generate Domain](https://docs.railway.com/networking/public-networking)
- [Railway CLI deploy](https://docs.railway.com/cli/deploying)
- [Подключение к БД через CLI](https://docs.railway.com/cli/connect)
- [Backups](https://docs.railway.com/volumes/backups)
- [Pricing](https://docs.railway.com/pricing)
