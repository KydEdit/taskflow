# Эксплуатация и безопасность

## Переменные окружения

| Имя | Обязательная | Назначение |
|---|:---:|---|
| `DATABASE_URL` | да | PostgreSQL connection string |
| `JWT_SECRET` | да | Подпись JWT; используйте 32+ случайных байта |
| `PORT` | нет | HTTP-порт, по умолчанию `8080` |
| `ALLOWED_ORIGINS` | нет | Origins через запятую, для отдельного dev-фронта |
| `STATIC_DIR` | нет | Папка production-сборки React |
| `AUTO_MIGRATE` | нет | Автомиграции, по умолчанию `true` |
| `BOOTSTRAP_COMPANY_NAME` | нет | Название первой компании |
| `BOOTSTRAP_ADMIN_EMAIL` | нет | Email первого администратора |
| `BOOTSTRAP_ADMIN_PASSWORD` | нет | Пароль первого администратора |

Никогда не передавайте `JWT_SECRET`, пароль администратора или `DATABASE_URL` в `VITE_*`: такие переменные попадают в публичный JS bundle.

## Миграции

Runner создаёт `schema_migrations`, берёт `.sql` по имени, выполняет часть до `-- +goose Down` в транзакции и записывает версию. PostgreSQL advisory lock защищает от одновременного старта нескольких экземпляров.

Правила:

1. Не редактируйте применённую миграцию.
2. Добавляйте следующую: `00007_description.sql`.
3. Всегда добавляйте `-- +goose Up` и `-- +goose Down`.
4. Сначала проверяйте на копии БД.
5. Для потенциально долгих изменений используйте отдельное окно обслуживания.

## Резервная копия

```bash
pg_dump "$DATABASE_URL" --format=custom --file=taskflow-$(date +%F).dump
```

Восстановление в пустую БД:

```bash
pg_restore --clean --if-exists --no-owner --dbname="$NEW_DATABASE_URL" taskflow-YYYY-MM-DD.dump
```

Проверьте политику backup/restore выбранного провайдера. Бесплатный тариф не следует считать резервной копией.

## Ротация JWT

Смена `JWT_SECRET` немедленно инвалидирует все активные токены. Это нормально при компрометации секрета, но пользователей потребуется предупредить о повторном входе.

## Логи и диагностика

- `database connection failed` — неверный URL, firewall/IP allowlist или SSL mode;
- `database migration failed` — смотрите имя миграции в сообщении, исправляйте новой миграцией;
- `bootstrap admin failed` — email/пароль не проходят валидацию или БД недоступна;
- `401` — токен истёк (24 часа), JWT secret сменился или заголовок неправильный;
- `403` — роль не разрешает действие;
- Render постоянно рестартует — проверьте `/health`, `PORT` и environment variables.

## Базовая защита production

- только HTTPS (Render включает managed TLS);
- уникальный длинный `JWT_SECRET`;
- отдельный сложный bootstrap-пароль;
- database user с доступом только к нужной БД;
- регулярный `pg_dump` или платные managed backups;
- review всех изменений миграций;
- включённый GitHub branch protection после стабилизации CI;
- не использовать локальные demo-credentials из `docker-compose.yml` в интернете.

## Известные границы текущей версии

- нет reset-password/email verification;
- JWT не имеет server-side revoke list;
- удаление пользователя, связанного с задачами, ограничено foreign key и потребует переназначения задач;
- аудит административных изменений пока не сохраняется;
- rate limiting следует добавить перед публичным production с реальными пользователями.
