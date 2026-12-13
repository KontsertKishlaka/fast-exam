# FAST-EXAM - АВТОНОМНЫЙ КОМПЛЕКТ ПОДГОТОВКИ К ДЭ (09.02.07)

Автономный комплект для оффлайн-подготовки на `Linux Ubuntu` (или Windows) без доступа к интернету по `КИМ 09.02.07-2-2027` (стек: `Go 1.27.5` + `PostgreSQL 18` + `HTML/CSS/JS`).

## СТРУКТУРА КОМПЛЕКТА

- [AGENTS.md](AGENTS.md) - регламент кода, оформления Markdown, обязательных проверок и правил Git-коммитов.
- `specs/` - перенесенная нормативная база экзамена:
  - [EXAM-RULES-AND-SCORING.md](specs/EXAM-RULES-AND-SCORING.md) - регламент и 75-балльная разбалловка.
  - [TASKS-REQUIREMENTS.md](specs/TASKS-REQUIREMENTS.md) - требования и типичные ошибки по Заданиям 1-4.
  - [SAMPLE-CHUDO-OBUV.md](specs/SAMPLE-CHUDO-OBUV.md) - разбор эталонного кейса "Чудо Обувь" и аномалий `.xlsx`.
  - [STACK-AND-WORKFLOW.md](specs/STACK-AND-WORKFLOW.md) - стек, структура проекта и план экзаменационного дня.
  - [EXAM-MENTOR-SKILL.md](specs/EXAM-MENTOR-SKILL.md) - программа подготовки по шагам.
- `guides/` - пошаговые методички ОТ и ДО:
  - [00-INFRA-AND-GIT.md](guides/00-INFRA-AND-GIT.md) - локальный PostgreSQL (`5432`) и Podman Compose (`5433`), `Go 1.27.5`, Git-коммиты.
  - [01-TASK1-DATABASE-AND-IMPORT.md](guides/01-TASK1-DATABASE-AND-IMPORT.md) - БД 3НФ, Draw.io ER-диаграмма без типов, чистка `.xlsx` в LibreOffice Calc -> CSV -> pgAdmin 4, `schema_and_data.sql`.
  - [02-TASK2-APP-CORE-AND-CATALOG.md](guides/02-TASK2-APP-CORE-AND-CATALOG.md) - каркас Go, `.env`, `embed`, палитра `Прил_3`, скидка `25%`, пороги остатков, подсветка `#ff8080`, `picture.png`.
  - [03-TASK3-AUTH-SEARCH-ORDER.md](guides/03-TASK3-AUTH-SEARCH-ORDER.md) - вход без пароля, ФИО в углу, живой поиск/фильтр/сортировка, 3 типа модалок, транзакция `FOR UPDATE`.
  - [04-TASK4-ADMIN-AND-SUBMISSION.md](guides/04-TASK4-ADMIN-AND-SUBMISSION.md) - роли Менеджера и Администратора, защита `403` на сервере, сборка бинарника, финальный дамп и сдача.
  - [05-EXAM-INVARIANTS-AND-CHECKLIST.md](guides/05-EXAM-INVARIANTS-AND-CHECKLIST.md) - перенос паттерна на новую предметную область, тайминг 3 ч. 30 мин. и чеклист перед `git push`.
- `reference/` - полностью рабочий, скомпилированный и протестированный эталон "Чудо Обувь" (включая `vendor/` и `sql/schema_and_data.sql`).
- `practice/` - чистая заготовка для твоей самостоятельной практики с `compose.yaml`, `.env.example`, `vendor/` и исходными файлами `input-chudo-obuv/`.

## БЫСТРЫЙ ПЛАН НА ДЕНЬ ПОДГОТОВКИ В КОЛЛЕДЖЕ

1. Прочитай [00-INFRA-AND-GIT.md](guides/00-INFRA-AND-GIT.md), подними PostgreSQL (локально на `5432` или через Podman на `5433`) и проверь сборку в `reference/`.
2. Открой `practice/` и пройди по порядку `guides/01` -> `guides/04`, делая после каждого задания проверку (`gofmt`, `go vet`, `go build`) и осмысленный `git commit`.
3. Если уперся в синтаксис или SQL-детали - сверяй свой код с листингами в `guides/` и файлами в `reference/`.
4. В конце дня сверь все пункты по чеклисту в [05-EXAM-INVARIANTS-AND-CHECKLIST.md](guides/05-EXAM-INVARIANTS-AND-CHECKLIST.md).
