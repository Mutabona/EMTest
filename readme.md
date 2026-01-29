# EMTest ![Go Version](https://img.shields.io/badge/go-1.25-blue)   

## Установка и запуск
```bash
git clone git@github.com:Mutabona/emtest.git
cd emtest
make build-run
```
## Переменные окружения
| Переменная         | Описание                  | Значение по умолчанию |
|--------------------|---------------------------|-----------------------|
| `DB_HOST`          | Хост базы данных          | `db`                  |
| `DB_PORT`          | Порт базы данных          | `5432`                |
| `DB_USER`          | Пользователь БД           | `postgres`            |
| `DB_NAME`          | Название базы данных      | `subscriptions_db`    |
| `DB_PASSWORD`      | Пароль БД                 | `postgres`            |
| `DB_SSL_MODE`      | Режим SSL                 | `disable`             |
| `APP_PORT`         | Порт приложения           | `8080`                |
| `APP_TIMEOUT`      | Таймаут запроса           | `5s`                  |
| `APP_BASE_PATH`    | Базовый путь для запроса  | `api/v1`              |

## Makefile
Команды:
- `make build-run` — собирает и запускает приложение с базой данных в Docker
- `make run` — запускает приложение и базу данных в Docker
- `make generate-docs` — генерирует swagger документацию

## Важные моменты
 - Если в директории, указанной в docker-compose как volume, уже лежит postgres, но более старой версии, может возникнуть конфликт, и потребуется поменять расположение volume
