-- ЕДИНЫЙ СКРИПТ БАЗЫ ДАННЫХ (3НФ): СТРУКТУРА И ДАННЫЕ "ЧУДО ОБУВЬ"
-- Целевая СУБД: PostgreSQL 18

BEGIN;

DROP TABLE IF EXISTS order_items CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS stock_items CASCADE;
DROP TABLE IF EXISTS sizes CASCADE;
DROP TABLE IF EXISTS products CASCADE;
DROP TABLE IF EXISTS manufacturers CASCADE;
DROP TABLE IF EXISTS subcategories CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS roles CASCADE;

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

-- СПРАВОЧНИК РОЛЕЙ
INSERT INTO roles (id, name) VALUES (1, 'Авторизованный пользователь');
INSERT INTO roles (id, name) VALUES (2, 'Администратор');
INSERT INTO roles (id, name) VALUES (3, 'Менеджер');

-- ПОЛЬЗОВАТЕЛИ
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (1, 'Иванов', 'Иван', 'Сергеевич', 'isivanov', 2);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (2, 'Петров', 'Пётр', 'Алексеевич', 'papetrov', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (3, 'Сидорова', 'Анна', 'Дмитриевна', 'asidorova', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (4, 'Кузнецова', 'Екатерина', 'Андреевна', 'ekuznetsova', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (5, 'Смирнов', 'Дмитрий', 'Владимирович', 'dsmirnov', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (6, 'Попов', 'Алексей', 'Николаевич', 'apopov', 2);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (7, 'Васильева', 'Ольга', 'Игоревна', 'ovasileva', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (8, 'Соколов', 'Павел', 'Викторович', 'psokolov', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (9, 'Михайлова', 'Татьяна', 'Юрьевна', 'tmikhailova', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (10, 'Новикова', 'Наталья', 'Сергеевна', 'nnovikova', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (11, 'Фёдоров', 'Андрей', 'Максимович', 'afedorov', 2);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (12, 'Морозов', 'Сергей', 'Павлович', 'smorozov', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (13, 'Волкова', 'Юлия', 'Александровна', 'jvolkova', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (14, 'Алексеев', 'Артём', 'Евгеньевич', 'aalekseev', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (15, 'Лебедева', 'Ирина', 'Владимировна', 'ilebedeva', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (16, 'Егоров', 'Никита', 'Денисович', 'negorov', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (17, 'Павлова', 'Елена', 'Петровна', 'epavlova', 1);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (18, 'Козлов', 'Роман', 'Олегович', 'rkozlov', 2);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (19, 'Степанова', 'Виктория', 'Романовна', 'vstepanova', 3);
INSERT INTO users (id, last_name, first_name, middle_name, login, role_id) VALUES (20, 'Николаев', 'Владимир', 'Иванович', 'vnikolaev', 1);

-- КАТЕГОРИИ
INSERT INTO categories (id, name) VALUES (1, 'Детская обувь');
INSERT INTO categories (id, name) VALUES (2, 'Женская обувь');
INSERT INTO categories (id, name) VALUES (3, 'Мужская обувь');

-- ПОДКАТЕГОРИИ
INSERT INTO subcategories (id, name) VALUES (1, 'Босоножки');
INSERT INTO subcategories (id, name) VALUES (2, 'Ботинки');
INSERT INTO subcategories (id, name) VALUES (3, 'Кроссовки');
INSERT INTO subcategories (id, name) VALUES (4, 'Сапоги');
INSERT INTO subcategories (id, name) VALUES (5, 'Туфли');

-- ПРОИЗВОДИТЕЛИ
INSERT INTO manufacturers (id, name) VALUES (1, 'Азимут');
INSERT INTO manufacturers (id, name) VALUES (2, 'Барбари');
INSERT INTO manufacturers (id, name) VALUES (3, 'Берестов');
INSERT INTO manufacturers (id, name) VALUES (4, 'Весна');
INSERT INTO manufacturers (id, name) VALUES (5, 'Здоровый шаг');
INSERT INTO manufacturers (id, name) VALUES (6, 'Карапуз');
INSERT INTO manufacturers (id, name) VALUES (7, 'Кожевенные традиции');
INSERT INTO manufacturers (id, name) VALUES (8, 'Лапушка');
INSERT INTO manufacturers (id, name) VALUES (9, 'Маленький франт');
INSERT INTO manufacturers (id, name) VALUES (10, 'Малыш-Спорт');
INSERT INTO manufacturers (id, name) VALUES (11, 'Модный силуэт');
INSERT INTO manufacturers (id, name) VALUES (12, 'Северята');
INSERT INTO manufacturers (id, name) VALUES (13, 'Стиль и комфорт');
INSERT INTO manufacturers (id, name) VALUES (14, 'Твой комфорт');
INSERT INTO manufacturers (id, name) VALUES (15, 'Топ-Топ');
INSERT INTO manufacturers (id, name) VALUES (16, 'Тёплые ножки');

-- РАЗМЕРЫ
INSERT INTO sizes (id, value) VALUES (1, 18);
INSERT INTO sizes (id, value) VALUES (2, 19);
INSERT INTO sizes (id, value) VALUES (3, 20);
INSERT INTO sizes (id, value) VALUES (4, 21);
INSERT INTO sizes (id, value) VALUES (5, 22);
INSERT INTO sizes (id, value) VALUES (6, 23);
INSERT INTO sizes (id, value) VALUES (7, 24);
INSERT INTO sizes (id, value) VALUES (8, 25);
INSERT INTO sizes (id, value) VALUES (9, 26);
INSERT INTO sizes (id, value) VALUES (10, 27);
INSERT INTO sizes (id, value) VALUES (11, 28);
INSERT INTO sizes (id, value) VALUES (12, 29);
INSERT INTO sizes (id, value) VALUES (13, 30);
INSERT INTO sizes (id, value) VALUES (14, 31);
INSERT INTO sizes (id, value) VALUES (15, 32);
INSERT INTO sizes (id, value) VALUES (16, 33);
INSERT INTO sizes (id, value) VALUES (17, 34);
INSERT INTO sizes (id, value) VALUES (18, 35);
INSERT INTO sizes (id, value) VALUES (19, 36);
INSERT INTO sizes (id, value) VALUES (20, 36.5);
INSERT INTO sizes (id, value) VALUES (21, 37);
INSERT INTO sizes (id, value) VALUES (22, 37.5);
INSERT INTO sizes (id, value) VALUES (23, 38);
INSERT INTO sizes (id, value) VALUES (24, 38.5);
INSERT INTO sizes (id, value) VALUES (25, 39);
INSERT INTO sizes (id, value) VALUES (26, 39.5);
INSERT INTO sizes (id, value) VALUES (27, 40);
INSERT INTO sizes (id, value) VALUES (28, 40.5);
INSERT INTO sizes (id, value) VALUES (29, 41);
INSERT INTO sizes (id, value) VALUES (30, 41.5);
INSERT INTO sizes (id, value) VALUES (31, 42);
INSERT INTO sizes (id, value) VALUES (32, 42.5);
INSERT INTO sizes (id, value) VALUES (33, 43);
INSERT INTO sizes (id, value) VALUES (34, 44);
INSERT INTO sizes (id, value) VALUES (35, 45);

-- ТОВАРЫ
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (1, 1, 3, 10, 'Кроссовки детские «Звёздочка» экокожа', 'IMG_KS_195217.png', 'Верх — экокожа (полиуретан на хлопковой основе), подкладка — хлопок 100%, подошва — ПВХ', 'Кроссовки детские «Звёздочка» экокожа. Производитель: ООО «Малыш-Спорт», г. Смоленск', 2190);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (2, 1, 3, 15, 'Кроссовки детские «Гонщик» экокожа', 'IMG_KS_195213.png', 'Верх — экокожа (микрофибра), подкладка — текстиль сетчатый (полиэстер), подошва — термопластичная резина (ТЭП)', 'Кроссовки детские «Гонщик» экокожа. Производитель: Фабрика «Топ-Топ», г. Киров', 2490);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (3, 1, 3, 8, 'Кроссовки детские «Радуга» экокожа перфорированная', 'IMG_KS_195222.png', 'Верх — экокожа перфорированная, вставки — нейлон, стелька — ортопедическая с латексной подушкой, подошва — ЭВА', 'Кроссовки детские «Радуга» экокожа перфорированная. Производитель: ИП Смирнова Л.В. (бренд «Лапушка»), г. Вологда', 1990);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (4, 1, 4, 16, 'Сапожки детские «Снежинка» зимние на меху', 'IMG_KB_185501.png', 'Верх — экокожа морозостойкая, утеплитель — искусственный мех (акрил 70%, полиэстер 30%), подкладка — флис, подошва — термоэластопласт (ТЭП)', 'Сапожки детские «Снежинка» зимние на меху. Производитель: ООО «Тёплые ножки», г. Новосибирск', 3490);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (5, 1, 4, 12, 'Сапожки детские «Медвежонок» демисезонные непромокаемые', 'IMG_KB_164816.png', 'Верх — плащёвая ткань с водоотталкивающей пропиткой (полиэстер 100%), отделка — экокожа, подкладка — микрофибра, мембрана — AirTex, подошва — резина', 'Сапожки детские «Медвежонок» демисезонные непромокаемые. Производитель: Компания «Северята», г. Архангельск', 3190);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (6, 1, 4, 4, 'Сапожки детские «Принцесса» кожаные', 'IMG_KB_164811.png', 'Верх — натуральная кожа (КРС), подкладка — шерсть натуральная (70%), байка (30%), стелька — войлочная, подошва — полиуретан', 'Сапожки детские «Принцесса» кожаные. Производитель: Мастерская «Весна», г. Тула', 4290);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (7, 1, 1, 5, 'Сандалии детские «Пчёлка» ортопедические летние', 'IMG_KSd_195207.png', 'Верх — нубук натуральный, подкладка — кожа растительного дубления, стелька — анатомическая с супинатором (латекс + пробка), подошва — каучук', 'Сандалии детские «Пчёлка» ортопедические летние. Производитель: ООО «Здоровый шаг», г. Воронеж', 2790);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (8, 1, 1, 6, 'Сандалии детские «Морячок» текстильные с фиксатором', 'IMG_KSd_185508.png', 'Верх — джинсовая ткань (хлопок 100%), окантовка — искусственная кожа, подкладка — хлопок, подошва — ЭВА лёгкая', 'Сандалии детские «Морячок» текстильные с фиксатором. Производитель: ИП Кузнецов А.Д. (бренд «Карапуз»), г. Краснодар', 1690);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (9, 1, 5, 9, 'Туфли детские «Бантик» лаковые праздничные', 'IMG_KSho_185512.png', 'Верх — искусственная лаковая кожа (ПВХ), носок усиленный — термопластичный полиуретан, подкладка — кожа искусственная дышащая, стелька — анатомическая с амортизацией, подошва — полиуретан', 'Туфли детские «Бантик» лаковые праздничные. Производитель: Дом обуви «Маленький франт», г. Москва', 2390);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (10, 2, 4, 2, 'Сапоги зимние натуральная кожа', 'IMG_WB_170905.png', 'Верх — натуральная кожа, подкладка — евромех, натуральный мех, текстильный утеплитель, подошва — резина', 'Сапоги женские зимние, нескользящая, устойчивая подошва, натуральный мех. Производитель: Дом обуви «Барбари», г. Новороссийск', 25000);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (11, 2, 4, 2, 'Сапоги осенние натуральная кожа', 'IMG_WB_170859.png', 'Верх — натуральная кожа, подкладка — текстильный утеплитель, стелька — текстиль, подошва — ТПР', 'Сапоги женские демисезонные из высококачественной натуральной кожи. Производитель: Дом обуви «Барбари», г. Новороссийск', 15000);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (12, 2, 4, 14, 'Сапоги трубы демисезонные замшевые', 'IMG_WB_170906.png', 'Верх — натуральная замша, утепленные, тракторная подошва, стелька — байка, подошва — резина', 'Сапоги женские демисезонные замшевые. Производитель: ОАО «Твой комфорт», г. Ярославль', 17000);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (13, 2, 1, 13, 'Босоножки «Песчаный берег» коричневые', 'IMG_WSd_174332.png', 'Верх — 100% козья кожа, подкладка — 100% кожа; подошва: 100% кожа', 'Коричневая кожаная модель с открытым носком, боковой пряжкой и закрытым каблуком. Производитель: ИП «Стиль и комфорт», г. Санкт-Петербург', 7500);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (14, 2, 1, 7, 'Женские босоножки «Черный кофе» со скульптурным каблуком', 'IMG_WSd_185156.png', 'Верх — кожа собственного производств, подкладка — кожа; подошва: резина', 'Открытый носок и ремешок со сборной пряжкой, низкий каблук и резиновая подошва гарантируют комфорт. Производитель: ЗАО «Кожевенные традиции», г. Вятка', 5600);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (15, 2, 1, 11, 'Босоножки женские «Летний бриз»', 'IMG_WSd_185551.png', 'Верх — натуральная кожа, подкладка — натуральная кожа, подошва — кожа', 'Босоножки женские кожаные белые, регулируемый ремешок, закрытый каблук и кожаная подошва. Производитель: ООО «Модный силуэт», г. Кострома', 7130);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (16, 2, 5, 11, 'Демисезонные туфли натуральная кожа', 'IMG_WSho_174409.png', 'Верх — натуральная овечья кожа, подкладка и стелька — натуральная овечья кожа, подошва — резина', 'Комфортные лаконичные лодочки, классический дизайна с современными акцентами. Производитель: ООО «Модный силуэт», г. Кострома', 12340);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (17, 2, 5, 7, 'Туфли женские натуральная кожа с металлическими вставками', 'IMG_WSho_185202.png', 'Верх — натуральная телячьей кожа, металлическая пряжка, подкладка и стелька— натуральная овечья кожа, подошва — резина', 'Стильные туфли для весеннего и летнего сезона. Производитель: ЗАО «Кожевенные традиции», г. Вятка', 7757);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (18, 2, 5, 13, 'Туфли классические лодочки натуральная кожа', 'IMG_WSho_185545.png', 'Верх — натуральная кожа, подкладка и стелька — натуральная кожа, подошва — тунит', 'Модель из натуральной кожи, классический острый носок и изящная шпилька. Производитель: ИП «Стиль и комфорт», г. Санкт-Петербург', 7550);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (19, 2, 3, 15, 'Кроссовки белые с оранжевым и красным', 'IMG_WS_174110.png', 'Верх — 70% кожа, 30% текстиль, подкладка — текстиль, подошва — резина', 'Многослойный верх из кожи и текстиля. Производитель: Фабрика «Топ-Топ», г. Киров', 9450);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (20, 2, 3, 15, 'Кроссовки летние кожаные', 'IMG_WS_185528.png', 'Верх — 87% кожа, 11% текстиль, 2% синтетика; подкладка: 100% текстиль; подошва: резина, пластик', 'Уверенность на каждом шагу. Материал обеспечивает долговечность и комфорт при носке. Производитель: Фабрика «Топ-Топ», г. Киров', 8565);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (21, 2, 3, 13, 'Кроссовки кожаные', 'IMG_WS_185535.png', 'Верх — натуральная кожа, подкладка — кожа, подошва — полиуретан', 'Кроссовки женские из натуральной кожи. Производитель: ИП «Стиль и комфорт», г. Санкт-Петербург', 8765);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (22, 2, 3, 13, 'Кроссовки «Стиль и комфорт»', 'IMG_WS_185538.png', 'Верх — 70% кожа, 20% полиамид, 10% полиуретан; подкладка — текстиль, подошва — ТПУ', 'Кроссовки женские из натуральной кожи и синтетических материалов, сетчатые вставки. Производитель: ИП «Стиль и комфорт», г. Санкт-Петербург', 7795);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (23, 3, 3, 1, 'Кроссовки для бега «Драйв»', 'IMG_MS_185531.png', 'Верх — сетка, подкладка — текстиль, подошва — резина', 'Сочетание стиля, комфорта и современных технологий. Производитель: Фабрика «Азимут», г. Санкт-Петербург', 6550);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (24, 3, 3, 1, 'Кроссовки «Азимут Бег»', 'IMG_MS_185532.png', 'Верх — 6% кожа, 29% текстиль, 15% полимерные материалы; подкладка — 100% текстиль; подошва — полимерные материалы, резина', 'Универсальный выбор для повседневного использования. Производитель: Фабрика «Азимут», г. Санкт-Петербург', 7890);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (25, 3, 3, 15, 'Кроссовки', 'IMG_MS_185533.png', 'Верх — 56% кожа, 29% текстиль, 15% полимерные материалы; подкладка — 100% текстиль; подошва — полимерные материалы, резина', 'Кроссовки для мужчин, идеальное сочетание стиля и комфорта. Производитель: Фабрика «Топ-Топ», г. Киров', 9567);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (26, 3, 5, 2, 'Черные туфли в классическом стиле — база для деловых образов', 'IMG_MSho_190514.png', 'Верх — натуральная кожа, подкладка — текстиль, стелька — натуральная кожа, подошва — резина', 'Модель выполнена из натуральной кожи, на резиновой подошве. Производитель: Дом обуви «Барбари», г. Новороссийск', 24569);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (27, 3, 5, 3, 'Туфли мужские светлые классика демисезонные', 'IMG_MSho_190518.png', 'Верх — натуральная кожа, подкладка — текстиль, стелька — натуральная кожа, подошва — ТЭП', 'Туфли на низком каблуке кожаные', 10155);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (28, 3, 5, 3, 'Туфли из натуральной кожи', 'IMG_MSho_191612.png', 'Верх — натуральная кожа, подкладка — натуральная кожа, стелька — натуральная кожа, подошва — резина', 'Модель выполнена из натуральной кожи, на резиновой подошве, поддеживает классический и деловой стиль образов. Производитель: Дом обуви «Берестов», г. Москва', 25625);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (29, 3, 2, 2, 'Ботинки мужские демисезонные', 'IMG_MB_174349.png', 'Верх — натуральная кожа, подкладка — текстиль, подошва — искусственный материал', 'Ботинки из натуральной кожи темно-коричневого и черного цвета на шнурках. Производитель: Дом обуви «Берестов», г. Москва', 21500);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (30, 3, 2, 7, 'Ботинки черные из натуральной кожи', 'IMG_MB_191200.png', 'Верх — натуральная кожа, подкладка — ворсин, стелька — ворсин, подошва — тунит', 'Ботинки представляют баланс традиций и современности. Выполнены из натуральной кожи насыщенного черного цвета. Производитель: ЗАО «Кожевенные традиции», г. Вятка', 14567);
INSERT INTO products (id, category_id, subcategory_id, manufacturer_id, name, image_name, composition, description, price) VALUES (31, 3, 2, 2, 'Ботинки зимние классические', 'IMG_MB_191205.png', 'Верх — натуральная кожа, подкладка — натуральный мех, стелька — натуральный мех, подошва — ТЭП', 'Выбор на каждый день — натуральная кожа, натуральный мех. Производитель: Дом обуви «Барбари», г. Новороссийск', 15670);

-- ОСТАТКИ ПО РАЗМЕРАМ
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (1, 1, 3, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (2, 1, 4, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (3, 1, 5, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (4, 1, 6, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (5, 1, 7, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (6, 1, 8, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (7, 2, 16, 2);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (8, 2, 17, 2);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (9, 3, 2, 30);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (10, 3, 3, 30);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (11, 4, 2, 15);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (12, 4, 3, 15);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (13, 5, 4, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (14, 5, 5, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (15, 5, 6, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (16, 6, 1, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (17, 6, 2, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (18, 6, 3, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (19, 7, 4, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (20, 7, 5, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (21, 7, 6, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (22, 7, 7, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (23, 8, 10, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (24, 8, 11, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (25, 8, 12, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (26, 8, 13, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (27, 9, 1, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (28, 9, 2, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (29, 9, 3, 7);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (30, 10, 19, 12);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (31, 10, 21, 12);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (32, 11, 25, 2);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (33, 11, 27, 2);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (34, 12, 21, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (35, 12, 25, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (36, 12, 27, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (37, 13, 19, 10);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (38, 13, 21, 10);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (39, 13, 23, 10);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (40, 13, 25, 10);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (41, 13, 27, 10);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (42, 14, 18, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (43, 15, 21, 23);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (44, 15, 25, 23);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (45, 15, 27, 23);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (46, 16, 19, 25);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (47, 16, 21, 25);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (48, 16, 23, 25);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (49, 17, 19, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (50, 17, 23, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (51, 17, 25, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (52, 17, 27, 4);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (53, 18, 18, 9);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (54, 18, 23, 9);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (55, 19, 18, 2);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (56, 19, 19, 2);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (57, 20, 21, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (58, 20, 22, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (59, 20, 23, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (60, 20, 24, 5);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (61, 21, 18, 16);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (62, 21, 19, 16);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (63, 21, 23, 16);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (64, 21, 25, 16);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (65, 22, 18, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (66, 22, 23, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (67, 23, 30, 18);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (68, 23, 31, 18);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (69, 23, 32, 18);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (70, 23, 33, 18);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (71, 24, 23, 50);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (72, 24, 24, 50);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (73, 24, 25, 50);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (74, 24, 26, 50);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (75, 24, 27, 50);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (76, 24, 29, 50);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (77, 25, 29, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (78, 25, 31, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (79, 25, 34, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (80, 26, 27, 23);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (81, 26, 29, 23);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (82, 26, 33, 23);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (83, 27, 31, 15);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (84, 27, 33, 15);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (85, 27, 34, 15);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (86, 28, 34, 3);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (87, 29, 29, 1);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (88, 29, 31, 1);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (89, 30, 31, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (90, 30, 33, 20);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (91, 31, 29, 30);
INSERT INTO stock_items (id, product_id, size_id, quantity) VALUES (92, 31, 31, 30);

-- ЗАКАЗЫ
INSERT INTO orders (id, user_id, order_date) VALUES (1, 3, '2026-04-02');
INSERT INTO orders (id, user_id, order_date) VALUES (2, 17, '2026-04-05');
INSERT INTO orders (id, user_id, order_date) VALUES (3, 7, '2026-04-08');
INSERT INTO orders (id, user_id, order_date) VALUES (4, 15, '2026-04-12');
INSERT INTO orders (id, user_id, order_date) VALUES (5, 12, '2026-04-18');
INSERT INTO orders (id, user_id, order_date) VALUES (6, 9, '2026-04-22');
INSERT INTO orders (id, user_id, order_date) VALUES (7, 14, '2026-04-25');
INSERT INTO orders (id, user_id, order_date) VALUES (8, 20, '2026-04-28');
INSERT INTO orders (id, user_id, order_date) VALUES (9, 5, '2026-05-05');
INSERT INTO orders (id, user_id, order_date) VALUES (10, 17, '2026-05-08');

-- ПОЗИЦИИ ЗАКАЗОВ
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (1, 1, 1, 3, 1, 2190);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (2, 1, 7, 5, 1, 2790);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (3, 2, 10, 19, 1, 25000);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (4, 2, 13, 23, 1, 7500);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (5, 3, 12, 21, 1, 17000);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (6, 3, 20, 21, 1, 8565);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (7, 3, 22, 18, 1, 7795);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (8, 4, 17, 23, 1, 7757);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (9, 4, 16, 23, 1, 12340);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (10, 4, 15, 25, 1, 7130);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (11, 4, 21, 19, 1, 8765);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (12, 4, 11, 25, 1, 15000);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (13, 5, 25, 29, 1, 9567);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (14, 5, 29, 29, 1, 21500);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (15, 5, 24, 25, 1, 7890);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (16, 6, 26, 27, 1, 24569);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (17, 6, 30, 31, 1, 14567);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (18, 6, 31, 29, 1, 15670);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (19, 7, 6, 1, 1, 4290);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (20, 7, 1, 4, 2, 2190);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (21, 7, 8, 11, 1, 1690);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (22, 8, 28, 34, 1, 25625);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (23, 8, 24, 27, 3, 7890);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (24, 8, 23, 33, 2, 6550);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (25, 9, 2, 16, 1, 2490);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (26, 9, 5, 5, 2, 3190);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (27, 10, 18, 18, 1, 7550);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (28, 10, 15, 21, 1, 7130);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (29, 10, 16, 19, 1, 12340);
INSERT INTO order_items (id, order_id, product_id, size_id, quantity, unit_price) VALUES (30, 10, 21, 18, 2, 8765);

-- СИНХРОНИЗАЦИЯ ПОСЛЕДОВАТЕЛЬНОСТЕЙ SERIAL
SELECT setval(pg_get_serial_sequence('roles', 'id'), COALESCE((SELECT MAX(id) FROM roles), 1));
SELECT setval(pg_get_serial_sequence('users', 'id'), COALESCE((SELECT MAX(id) FROM users), 1));
SELECT setval(pg_get_serial_sequence('categories', 'id'), COALESCE((SELECT MAX(id) FROM categories), 1));
SELECT setval(pg_get_serial_sequence('subcategories', 'id'), COALESCE((SELECT MAX(id) FROM subcategories), 1));
SELECT setval(pg_get_serial_sequence('manufacturers', 'id'), COALESCE((SELECT MAX(id) FROM manufacturers), 1));
SELECT setval(pg_get_serial_sequence('products', 'id'), COALESCE((SELECT MAX(id) FROM products), 1));
SELECT setval(pg_get_serial_sequence('sizes', 'id'), COALESCE((SELECT MAX(id) FROM sizes), 1));
SELECT setval(pg_get_serial_sequence('stock_items', 'id'), COALESCE((SELECT MAX(id) FROM stock_items), 1));
SELECT setval(pg_get_serial_sequence('orders', 'id'), COALESCE((SELECT MAX(id) FROM orders), 1));
SELECT setval(pg_get_serial_sequence('order_items', 'id'), COALESCE((SELECT MAX(id) FROM order_items), 1));

COMMIT;
