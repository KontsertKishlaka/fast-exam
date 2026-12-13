# МЕТОДИЧКА 01. ЗАДАНИЕ 1 - БАЗА ДАННЫХ 3НФ, ER-ДИАГРАММА И ИМПОРТ XLSX

Задание 1 оценивается до `15.00` баллов (ориентир времени на экзамене - `50` минут). На этом этапе создается схема БД в третьей нормальной форме (3НФ), строится ER-диаграмма в `.pdf`, чистятся и загружаются таблицы `.xlsx` через LibreOffice Calc / Excel и pgAdmin 4, а затем выгружается единый скрипт `sql/schema_and_data.sql`.

## 1. ПРОЕКТИРОВАНИЕ СХЕМЫ БД В 3НФ

### АНАЛИЗ СУЩНОСТЕЙ ИЗ ПРИЛ_1 И ПРИЛ_2

Из исходных таблиц `Users_import.xlsx`, `Sizes_import.xlsx`, `Products_import.xlsx`, `Stock_Items_import.xlsx` и `Orders_import.xlsx` выделяются 10 таблиц:

1. `roles` (`id`, `name`) - справочник ролей (`Администратор`, `Менеджер`, `Авторизованный пользователь`). Выносится из `users`, чтобы не дублировать текст роли.
2. `users` (`id`, `last_name`, `first_name`, `middle_name`, `login`, `role_id`) - пользователи, `login` уникален, пароль не хранится.
3. `categories` (`id`, `name`) - категории (`Детская обувь`, `Женская обувь`, `Мужская обувь`).
4. `subcategories` (`id`, `name`) - подкатегории (`Босоножки`, `Ботинки`, `Кроссовки`, `Сапоги`, `Туфли`). Не привязана к одной категории, потому что одни и те же виды есть и в детской, и во взрослой обуви.
5. `manufacturers` (`id`, `name`) - справочник производителей (16 уникальных фабрик/брендов).
6. `products` (`id`, `category_id`, `subcategory_id`, `manufacturer_id`, `name`, `image_name`, `composition`, `description`, `price`) - модели обуви. Уникальность задается парой `(name, manufacturer_id)`.
7. `sizes` (`id`, `value`) - справочник размеров от `18` до `45`.
8. `stock_items` (`id`, `product_id`, `size_id`, `quantity`) - остаток по паре `(product_id, size_id)`. Обязателен `CHECK (quantity >= 0)`.
9. `orders` (`id`, `user_id`, `order_date`) - шапка заказа (дата и клиент).
10. `order_items` (`id`, `order_id`, `product_id`, `size_id`, `quantity`, `unit_price`) - строки заказа. `unit_price` фиксируется на момент оформления, чтобы будущие скидки или изменение прайса не портили историю старых заказов.

### ЛОВУШКИ ЗАДАНИЯ 1 (НА ЧЕМ ТЕРЯЮТ БАЛЛЫ)

- **Полуразмеры в `sizes`:** в `Sizes_import.xlsx` есть `36.5`, `37.5`, `38.5`, `39.5`, `40.5`, `41.5`, `42.5`. Если поставить `INTEGER`, импорт упадет. Правильный тип - `NUMERIC(4, 1)`.
- **Нарушение 3НФ:** хранение названия категории, производителя или роли строкой прямо в `products` или `users`.
- **Смешение стиля имен:** нельзя называть одну таблицу `Users`, а другую `order_items`. Везде в SQL только `snake_case`.
- **Ограничения `FK` и `CHECK`:** обязательно укажи `ON UPDATE CASCADE`, `ON DELETE RESTRICT` (для справочников и товаров в заказах) и `ON DELETE CASCADE` (для `order_items -> orders`), а также `CHECK (quantity >= 0)` в `stock_items` и `CHECK (quantity > 0)` в `order_items`.

### ПОЛНЫЙ SQL-СКРИПТ СОЗДАНИЯ ТАБЛИЦ (DDL)

```sql
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    last_name VARCHAR(100) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    middle_name VARCHAR(100) NOT NULL,
    login VARCHAR(100) NOT NULL UNIQUE,
    role_id INTEGER NOT NULL REFERENCES roles(id) ON UPDATE CASCADE ON DELETE RESTRICT
);

CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE subcategories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE manufacturers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL UNIQUE
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    category_id INTEGER NOT NULL REFERENCES categories(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    subcategory_id INTEGER NOT NULL REFERENCES subcategories(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    manufacturer_id INTEGER NOT NULL REFERENCES manufacturers(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    image_name VARCHAR(255) NOT NULL DEFAULT '',
    composition TEXT NOT NULL,
    description TEXT NOT NULL,
    price NUMERIC(10, 2) NOT NULL CHECK (price > 0),
    UNIQUE (name, manufacturer_id)
);

CREATE TABLE sizes (
    id SERIAL PRIMARY KEY,
    value NUMERIC(4, 1) NOT NULL UNIQUE CHECK (value > 0)
);

CREATE TABLE stock_items (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON UPDATE CASCADE ON DELETE CASCADE,
    size_id INTEGER NOT NULL REFERENCES sizes(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    UNIQUE (product_id, size_id)
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    order_date DATE NOT NULL DEFAULT CURRENT_DATE
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON UPDATE CASCADE ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    size_id INTEGER NOT NULL REFERENCES sizes(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),
    UNIQUE (order_id, product_id, size_id)
);
```

## 2. ER-ДИАГРАММА В DRAW.IO (БЕЗ ТИПОВ ДАННЫХ)

Требование КИМ: ER-диаграмма в формате `.pdf` должна содержать таблицы, связи между ними, атрибуты, `PK` и `FK`. Типы данных указывать **не нужно**.

### БЫСТРЫЙ ПОРЯДОК В DRAW.IO НА UBUNTU

1. Открой `Draw.io` -> слева раздел `Entity Relation`.
2. Выбери блок `Table` (с двумя колонками: слева `PK`/`FK`, справа имя атрибута).
3. Создай 10 таблиц, перечисли поля в `snake_case`, проставь `PK` и `FK`.
4. Соедини таблицы стрелками связи "один ко многим" (`1..*`):
   - `roles` 1 -> * `users`
   - `users` 1 -> * `orders`
   - `categories` 1 -> * `products`
   - `subcategories` 1 -> * `products`
   - `manufacturers` 1 -> * `products`
   - `products` 1 -> * `stock_items`
   - `sizes` 1 -> * `stock_items`
   - `orders` 1 -> * `order_items`
   - `products` 1 -> * `order_items`
   - `sizes` 1 -> * `order_items`
5. Экспортируй схему через `File -> Export as -> PDF...` в `docs/er_diagram.pdf` (исходник `.drawio` тоже можно сохранить рядом или только `.pdf`).
6. Пример связей для самопроверки лежит в [ER-DIAGRAM.md](../reference/docs/ER-DIAGRAM.md).

## 3. РУЧНАЯ ЧИСТКА XLSX И ИМПОРТ ЧЕРЕЗ LIBREOFFICE CALC И PGADMIN 4

Для тренировки в `practice/input-chudo-obuv/` лежат оригинальные файлы из `Прил_2`. Ниже - все реальные аномалии, которые нужно исправить до импорта.

### СПИСОК АНОМАЛИЙ В ИСХОДНИКАХ

1. **`Users_import.xlsx` (20 строк):**
   - В заголовке опечатка `Отчетсво` вместо `Отчество`.
   - Роль написана текстом (при нормализации заменяется на `role_id`).
2. **`Sizes_import.xlsx` (35 строк):**
   - Размеры `36.5`..`42.5` с точкой. Убедись, что LibreOffice Calc не превратил точку в запятую при сохранении CSV (в настройках локали/столбца нужен формат с точкой, либо замена `,` -> `.`).
3. **`Products_import.xlsx` (31 строка) против `Stock_Items_import.xlsx` (92 строки) и `Orders_import.xlsx` (30 строк):**
   - **Хвостовой пробел:** в `Products_import.xlsx` строка `"Кроссовки Азимут Бег "` (в Excel с кавычками-елочками) заканчивается пробелом, а в остатках и заказах пробела нет.
   - **Неразрывный пробел (`\xa0`):** в `Products_import.xlsx` строка `"Туфли женские натуральная кожа\xa0с металлическими вставками"` содержит неразрывный пробел перед `"с"`, а в остатках и заказах там обычный пробел.
   - **Усеченное название:** в `Products_import.xlsx` товар называется `"Черные туфли в классическом стиле - база для деловых образов"` (в Excel с длинным тире), а в остатках и заказах - `"Черные туфли в классическом стиле"`. Приведи имя в остатках и заказах (или в товарах) к единому виду, чтобы `JOIN` по имени и производству не потерял строки.
4. **`Orders_import.xlsx` (30 строк, 10 заказов):**
   - **Даты Excel:** числа `46114..46150` (серийные дни с эпохи `1899-12-30`). В LibreOffice Calc выдели столбец `Дата заказа`, открой `Формат -> Ячейки -> Дата` и задай код формата `YYYY-MM-DD` (получатся даты с `2026-04-02` по `2026-05-08`).
   - **Денормализация:** в каждой строке продублированы `ФИО`, `Категория`, `Наименование`, `Производство`, `Цена за единицу`. При загрузке шапка заказа (`id`, `user_id`, `order_date`) уходит в `orders` (10 строк), а позиции - в `order_items` (30 строк).

### КАК ОЧИСТИТЬ И ЗАГРУЗИТЬ ДАННЫЕ БЕЗ СКРИПТОВ (НАДЕЖНЫЙ ПУТЬ ЧЕРЕЗ STAGING)

Пытаться вручную расставить числовые `category_id` и `product_id` в Excel легко с ошибкой. Намного быстрее и надежнее использовать временные `staging`-таблицы в PostgreSQL:

1. **Очистка в LibreOffice Calc:**
   - В `Products_import.xlsx` сделай `Поиск и замена` (`Ctrl+H`): скопируй невидимый символ между `кожа` и `с` из проблемной ячейки в поле "Найти", в "Заменить" поставь обычный пробел.
   - Убери пробел в конце `"Кроссовки ... Азимут Бег"` (можно функцией `=СЖПРОБЕЛЫ(D2)` или `=TRIM(D2)` для всего столбца названий и вставкой "Только значения").
   - В `Stock_Items_import.xlsx` и `Orders_import.xlsx` замени `"Черные туфли в классическом стиле"` на полное название из `Products_import.xlsx` (проверь точное совпадение через `=ВПР(...)` / `=VLOOKUP(...)` прямо в Calc до экспорта).
   - В `Orders_import.xlsx` отформатируй столбец `Дата заказа` как `YYYY-MM-DD`.
   - Сохрани каждый из 5 листов как `CSV` (`UTF-8`, разделитель `,` или `;` - запомни выбранный разделитель для pgAdmin).

2. **Загрузка CSV в `staging`-таблицы через pgAdmin 4:**
   Создай 5 временных плоских таблиц (в точности по колонкам CSV):

```sql
CREATE TEMP TABLE stg_users (
    last_name TEXT,
    first_name TEXT,
    middle_name TEXT,
    login TEXT,
    role_name TEXT
);
```

Если загружаешь через графический мастер pgAdmin `Import/Export Data`, создай не `TEMP`, а обычные временные таблицы `stg_users`, `stg_sizes`, `stg_products`, `stg_stock_items`, `stg_orders`, импортируй туда 5 CSV с опцией `Header = Yes`, `Encoding = UTF8`, а затем перелей в рабочую схему 3НФ через SQL:

```sql
INSERT INTO roles (name)
SELECT DISTINCT TRIM(role_name) FROM stg_users ORDER BY 1;

INSERT INTO users (last_name, first_name, middle_name, login, role_id)
SELECT TRIM(u.last_name), TRIM(u.first_name), TRIM(u.middle_name), TRIM(u.login), r.id
FROM stg_users u
JOIN roles r ON r.name = TRIM(u.role_name);

INSERT INTO categories (name)
SELECT DISTINCT TRIM(category_name) FROM stg_products ORDER BY 1;

INSERT INTO subcategories (name)
SELECT DISTINCT TRIM(subcategory_name) FROM stg_products ORDER BY 1;

INSERT INTO manufacturers (name)
SELECT DISTINCT TRIM(manufacturer_name) FROM stg_products ORDER BY 1;

INSERT INTO sizes (value)
SELECT REPLACE(TRIM(size_value), ',', '.')::NUMERIC(4,1) FROM stg_sizes;

INSERT INTO products (category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price)
SELECT
    c.id,
    sc.id,
    m.id,
    TRIM(p.name),
    TRIM(p.image_name),
    TRIM(p.composition),
    TRIM(p.description),
    REPLACE(TRIM(p.price), ',', '.')::NUMERIC(10,2)
FROM stg_products p
JOIN categories c ON c.name = TRIM(p.category_name)
JOIN subcategories sc ON sc.name = TRIM(p.subcategory_name)
JOIN manufacturers m ON m.name = TRIM(p.manufacturer_name);

INSERT INTO stock_items (product_id, size_id, quantity)
SELECT p.id, s.id, st.quantity::INTEGER
FROM stg_stock_items st
JOIN manufacturers m ON m.name = TRIM(st.manufacturer_name)
JOIN products p ON p.name = TRIM(st.product_name) AND p.manufacturer_id = m.id
JOIN sizes s ON s.value = REPLACE(TRIM(st.size_value), ',', '.')::NUMERIC(4,1);

INSERT INTO orders (id, user_id, order_date)
SELECT DISTINCT
    o.order_no::INTEGER,
    u.id,
    o.order_date::DATE
FROM stg_orders o
JOIN users u ON (u.last_name || ' ' || u.first_name || ' ' || u.middle_name) = TRIM(o.fio)
ORDER BY 1;

INSERT INTO order_items (order_id, product_id, size_id, quantity, unit_price)
SELECT
    o.order_no::INTEGER,
    p.id,
    s.id,
    o.quantity::INTEGER,
    REPLACE(TRIM(o.unit_price), ',', '.')::NUMERIC(10,2)
FROM stg_orders o
JOIN manufacturers m ON m.name = TRIM(o.manufacturer_name)
JOIN products p ON p.name = TRIM(o.product_name) AND p.manufacturer_id = m.id
JOIN sizes s ON s.value = REPLACE(TRIM(o.size_value), ',', '.')::NUMERIC(4,1);

SELECT setval(pg_get_serial_sequence('orders', 'id'), COALESCE((SELECT MAX(id) FROM orders), 1));

DROP TABLE stg_orders, stg_stock_items, stg_products, stg_sizes, stg_users;
```

### КОНТРОЛЬНАЯ СВЕРКА ПОСЛЕ ИМПОРТА

Обязательно проверь количество строк во всех 10 таблицах:

```sql
SELECT 'roles' AS tbl, COUNT(*) FROM roles
UNION ALL SELECT 'users', COUNT(*) FROM users
UNION ALL SELECT 'categories', COUNT(*) FROM categories
UNION ALL SELECT 'subcategories', COUNT(*) FROM subcategories
UNION ALL SELECT 'manufacturers', COUNT(*) FROM manufacturers
UNION ALL SELECT 'products', COUNT(*) FROM products
UNION ALL SELECT 'sizes', COUNT(*) FROM sizes
UNION ALL SELECT 'stock_items', COUNT(*) FROM stock_items
UNION ALL SELECT 'orders', COUNT(*) FROM orders
UNION ALL SELECT 'order_items', COUNT(*) FROM order_items;
```

Эталонные значения для "Чудо Обувь":

- `roles`: `3`
- `users`: `20`
- `categories`: `3`
- `subcategories`: `5`
- `manufacturers`: `16`
- `products`: `31`
- `sizes`: `35`
- `stock_items`: `92`
- `orders`: `10`
- `order_items`: `30`

Если в `stock_items` получилось меньше `92` или в `order_items` меньше `30` - значит не дочистил одну из трех аномалий имен в Excel.

## 4. ЭКСПОРТ ЕДИНОГО СКРИПТА SCHEMA_AND_DATA.SQL

КИМ требует единый `.sql` со структурой **и** данными `INSERT`.

### СПОСОБ 1. ЧЕРЕЗ PG_DUMP (НАДЕЖНЕЕ И БЫСТРЕЕ)

Локальный PostgreSQL:

```bash
pg_dump -h localhost -p 5432 -U postgres -d chudo_obuv \
  --clean --if-exists --inserts --column-inserts -f sql/schema_and_data.sql
```

Podman Compose:

```bash
podman exec app_postgres pg_dump -U postgres -d chudo_obuv \
  --clean --if-exists --inserts --column-inserts > sql/schema_and_data.sql
```

### СПОСОБ 2. ЧЕРЕЗ PGADMIN 4

Правый клик по базе `chudo_obuv` -> `Backup...`:

- Format: `Plain`
- Filename: `sql/schema_and_data.sql`
- Вкладка `Data Options`: включи `Use INSERT commands` (чтобы вместо `COPY` были переносимые `INSERT INTO`).

### ПРОВЕРКА ВОССТАНОВЛЕНИЯ С НУЛЯ

Выполни созданный скрипт в чистой базе (или через `psql`) и убедись, что нет ни одной ошибки. Полный эталон скрипта для сверки лежит в [schema_and_data.sql](../reference/sql/schema_and_data.sql).

## 5. ЧЕКЛИСТ ЗАДАНИЯ 1 И КОММИТ

Критерий готовности:

- В `practice/docs/er_diagram.pdf` выгружена ER-диаграмма без типов данных, с `PK`, `FK` и связями.
- В `practice/sql/schema_and_data.sql` лежит единый скрипт (`CREATE TABLE` + `INSERT`), дающий ровно `3 / 20 / 3 / 5 / 16 / 31 / 35 / 92 / 10 / 30` строк.
- Поле `sizes.value` имеет тип `NUMERIC(4,1)`.

Пример коммита:

```text
feat(db): создана схема БД в 3НФ и импортированы данные

- db: описаны 10 таблиц в 3НФ с внешними ключами и проверками CHECK
- seed: очищены csv из Прил_2 и загружены все записи без потерь
- docs: добавлена ER-диаграмма в формате pdf без типов данных
- проверка: COUNT(*) совпал по всем таблицам, дамп развернут с нуля
```

Следующий шаг - [02-TASK2-APP-CORE-AND-CATALOG.md](02-TASK2-APP-CORE-AND-CATALOG.md).
