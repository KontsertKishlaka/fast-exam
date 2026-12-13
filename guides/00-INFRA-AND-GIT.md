# МЕТОДИЧКА 00. ИНФРАСТРУКТУРА, ОКРУЖЕНИЕ UBUNTU И ДИСЦИПЛИНА GIT

Цель этапа - поднять рабочую среду на `Linux Ubuntu` (дома или в колледже без интернета), проверить `Go 1.27.5` и `PostgreSQL 18` (два варианта: локальная СУБД и `Podman Compose`), а также отработать правила мелких коммитов.

## 1. КАК УСТРОЕН ЭТОТ КОМПЛЕКТ

В корне репозитория находятся четыре рабочие зоны:

- `specs/` - перенесенная база правил КИМ, критерии 75 баллов и разбор кейса "Чудо Обувь".
- `guides/` - пошаговые методички от инфраструктуры до сдачи проекта.
- `reference/` - готовый проверенный эталон приложения "Чудо Обувь" с `vendor/` и `sql/schema_and_data.sql`.
- `practice/` - чистая заготовка для твоей самостоятельной работы. Пиши код именно там, сверяясь с `guides/` и `reference/` только после собственной попытки или при тупике.

## 2. ПРОВЕРКА БАЗОВЫХ ИНСТРУМЕНТОВ НА UBUNTU

Открой терминал и проверь версии:

```bash
go version
git --version
psql --version
podman --version
```

Ожидаемая версия Go - `go1.27.5`. Если в `practice/` уже лежит папка `vendor/`, сборка и проверка работают полностью без интернета через флаг `-mod=vendor`:

```bash
go vet -mod=vendor ./...
go build -mod=vendor -o app ./cmd/app
```

Настрой локальный Git (если работаешь на новом ПК в колледже):

```bash
git config user.name "Твое Имя"
git config user.email "your@email.example"
```

## 3. НАСТРОЙКА ПОДКЛЮЧЕНИЯ К POSTGRESQL (ДВА ВАРИАНТА)

Скопируй шаблон `.env.example` в `.env` внутри папки, где работаешь (`practice/` или `reference/`):

```bash
cd practice
cp .env.example .env
```

Файл `.env` уже добавлен в `.gitignore` и никогда не должен попадать в Git. Далее выбери один из двух вариантов запуска БД.

### ВАРИАНТ А. ЛОКАЛЬНЫЕ POSTGRESQL И PGADMIN (ПОРТ 5432)

Используй этот вариант, если на машине в колледже уже установлен системный `PostgreSQL` и десктопный `pgAdmin 4` (или `DBeaver`).

1. Проверь статус службы и доступность порта `5432`:

```bash
sudo systemctl status postgresql
pg_isready -h localhost -p 5432
```

Если служба остановлена, запусти ее:

```bash
sudo systemctl start postgresql
```

1. Задай пароль пользователю `postgres` и создай учебную базу `chudo_obuv`:

```bash
sudo -u postgres psql -c "ALTER USER postgres WITH PASSWORD 'change_me';"
sudo -u postgres psql -c "CREATE DATABASE chudo_obuv;"
```

1. В `.env` укажи параметры локальной БД:

```dotenv
DB_HOST="localhost"
DB_PORT=5432
DB_NAME="chudo_obuv"
DB_USER="postgres"
DB_PASSWORD="change_me"
APP_PORT=8080
```

1. В локальном `pgAdmin 4` создай подключение (`Register -> Server`):
   - Вкладка `General`: Name = `local-postgres`
   - Вкладка `Connection`: Host = `localhost`, Port = `5432`, Maintenance database = `chudo_obuv`, Username = `postgres`, Password = твой пароль.

### ВАРИАНТ Б. PODMAN COMPOSE (POSTGRESQL 18 + PGADMIN 4, ПОРТ 5433)

Используй этот вариант, если на машине установлен `Podman`, либо если нужно изолироваться от системного PostgreSQL (чтобы не конфликтовать со штатным портом `5432`).

1. В `.env` задай порт `5433` и учетные данные контейнеров:

```dotenv
DB_HOST="localhost"
DB_PORT=5433
DB_NAME="chudo_obuv"
DB_USER="postgres"
DB_PASSWORD="change_me"
DB_CONTAINER_NAME="app_postgres"

PGADMIN_DEFAULT_EMAIL="admin@example.com"
PGADMIN_DEFAULT_PASSWORD="change_me"
PGADMIN_PORT=5050
PGADMIN_CONTAINER_NAME="app_pgadmin"

APP_PORT=8080
```

1. Подними контейнеры из папки с `compose.yaml`:

```bash
podman compose up -d
podman ps
```

1. Проверь готовность БД внутри контейнера:

```bash
podman exec -it app_postgres pg_isready -U postgres -d chudo_obuv
```

1. Открой `pgAdmin 4` в браузере по адресу `http://localhost:5050`.
   Важная ловушка при подключении сервера внутри `pgAdmin` из контейнера:
   - Контейнеры `postgres` и `pgadmin` работают в одной внутренней сети `db_network`.
   - Поэтому в `pgAdmin` в поле `Host name/address` нужно указать **`postgres`** (имя сервиса из `compose.yaml`), а порт - **`5432`** (внутренний порт контейнера).
   - Само Go-приложение запускается на хосте Ubuntu, поэтому в `.env` для него указаны `DB_HOST=localhost` и `DB_PORT=5433`.

### ПОЛЕЗНЫЕ КОМАНДЫ PODMAN ДЛЯ ОТЛАДКИ

```bash
podman compose logs postgres
podman compose down
# Полный сброс тома БД (если нужно начать импорт с чистого листа):
podman compose down -v
```

## 4. СТАНДАРТ КОДА И ПРАВИЛА КОММИТОВ

### ОБЯЗАТЕЛЬНЫЕ ПРАВИЛА КОДА ПО КИМ И AGENTS.MD

1. **Не более одной команды в строке.** Не пиши `a := 1; b := 2` или вложенные вызовы, мешающие чтению. Для ошибок пиши вызов на одной строке, проверку `if err != nil` на следующей.
2. **Единое именование:** Go - `CamelCase` / `camelCase`, SQL - `snake_case`, JS - `camelCase`, CSS - `kebab-case`.
3. **Комментарии только про "почему"**: не комментируй очевидные присваивания и циклы, поясняй только неочевидную бизнес-логику, порядок блокировок или граничные переходы.
4. **Минимализм:** без лишних интерфейсов, оберток и библиотек. Стандартная библиотека Go (`net/http`, `html/template`, `database/sql`, `embed`) закрывает все требования КИМ.

### ОБЯЗАТЕЛЬНАЯ ПРОВЕРКА ПЕРЕД КАЖДЫМ КОММИТОМ

```bash
gofmt -w .
gofmt -l .
go vet -mod=vendor ./...
go build -mod=vendor -o /dev/null ./cmd/app
```

Вывод `gofmt -l .` должен быть пустым. Если правил `.md`-файлы, дополнительно проверь `markdownlint-cli2`.

### ФОРМАТ СООБЩЕНИЯ КОММИТА

```text
<type>(<scope>): <описание строчными без точки и без буквы е с точками>

- <область 1>: <конкретика>
- <область 2>: <конкретика>
- проверка: <какие команды и сценарии проверены>
```

Допустимые типы: `feat`, `fix`, `refactor`, `docs`, `style`, `build`, `chore`.
Допустимые области (`scope`): `infra`, `db`, `seed`, `config`, `auth`, `catalog`, `orders`, `admin`, `ui`, `docs`, `lint`.

Правила оформления заголовка и тела:

- Длина любой строки не более `72` символов.
- Запрещена буква `е` с двумя точками (`U+0451`) - пиши `е` (`обновлен`, `расчет`, `завершен`).
- Запрещена точка в конце заголовка.
- Формулировка в виде факта: `добавлен`, `реализован`, `исправлен`, `вынесен`, `настроен`.
- В одном коммите - одно логическое изменение (не мешай `feat` с `refactor` или `docs`).

### ПЕРВАЯ МИКРО-ПРАКТИКА (ШАГ 0)

1. Настрой `.env` в `practice/` и убедись, что PostgreSQL отвечает.
2. Проверь `git status` и `git log -n 3` в корне `fast-exam`.
3. Сделай пробную проверку сборки в `reference/`:

```bash
cd ../reference
go test -mod=vendor ./...
go build -mod=vendor -o /dev/null ./cmd/app
```

Когда проба прошла чисто, переходи к [01-TASK1-DATABASE-AND-IMPORT.md](01-TASK1-DATABASE-AND-IMPORT.md).
