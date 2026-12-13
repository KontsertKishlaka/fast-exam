# МЕТОДИЧКА 02. ЗАДАНИЕ 2 - КАРКАС GO, ДИЗАЙН-СИСТЕМА И КАТАЛОГ

Задание 2 оценивается до `10.00` баллов (ориентир времени - `40` минут). На этом этапе поднимается Go-приложение (`Go 1.27.5`), чтение `.env`, подключение к PostgreSQL через `database/sql` + `pgx/v5/stdlib`, встраивание ассетов через `embed`, главная форма каталога строго по макету КИМ, расчет скидки `25%` и индикаторы остатков.

## 1. ЦЕЛЕВАЯ СТРУКТУРА ПРОЕКТА И СТИЛЬ КОДА

```text
practice/
  cmd/app/main.go          - точка входа, запуск HTTP-сервера
  internal/
    config/config.go       - загрузка .env и сборка DSN
    db/db.go               - подключение к PostgreSQL и SQL-запросы
    models/models.go       - структуры, скидка 25%, пороги остатков
    handlers/handlers.go   - HTTP-маршруты и рендеринг шаблонов
  web/
    embed.go               - директивы //go:embed static templates
    static/
      css/style.css        - стиль интерфейса по Прил_3
      js/app.js            - живой поиск, модальные окна, валидация
      images/              - logo.png, favicon.ico, picture.png, products/*.png
    templates/             - HTML-шаблоны страниц
  sql/schema_and_data.sql  - дамп БД из Задания 1
  docs/er_diagram.pdf      - ER-диаграмма из Задания 1
```

### ПОЧЕМУ ТАКАЯ АРХИТЕКТУРА (BEST PRACTICE)

1. **`database/sql` + `pgx/v5/stdlib`:** используем стандартный интерфейс Go (`*sql.DB`, `*sql.Tx`, `sql.ErrNoRows`). Код проще, совпадает со штатной документацией Go и не привязывает тебя к проприетарному API драйвера.
2. **`//go:embed` для статики и шаблонов:** после `go build` получается один бинарный файл. При запуске на другой машине или при проверке экспертом ничего не отвалится из-за неверного текущего каталога.
3. **SSR `html/template` + тонкий JS:** верстка карточки написана один раз в `_cards.html`. Этот же фрагмент рендерится и при первой загрузке `/`, и при живом поиске. Никакого дублирования HTML в JS.
4. **Не более одной команды в строке:** вызов функции на одной строке, проверка `if err != nil` на следующей.

## 2. КОНФИГУРАЦИЯ И ПОДКЛЮЧЕНИЕ К БД

### ПОЛНЫЙ ЛИСТИНГ `internal/config/config.go`

```go
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config хранит параметры подключения к БД и порт HTTP-сервера.
type Config struct {
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	AppPort    string
}

// Load загружает параметры из .env (если файл есть) и переменных окружения.
func Load() (Config, error) {
	// Игнорируем отсутствие .env, чтобы приложение работало и при экспорте переменных в ОС.
	_ = godotenv.Load()

	cfg := Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBName:     getEnv("DB_NAME", "chudo_obuv"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		AppPort:    getEnv("APP_PORT", "8080"),
	}

	if cfg.DBName == "" || cfg.DBUser == "" {
		return cfg, fmt.Errorf("не заданы обязательные параметры DB_NAME или DB_USER")
	}

	return cfg, nil
}

// DSN формирует строку подключения к PostgreSQL для драйвера pgx/stdlib.
func (c Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
```

### ПОЛНЫЙ ЛИСТИНГ `cmd/app/main.go`

```go
package main

import (
	"log"
	"net/http"

	"chudo-obuv/internal/config"
	"chudo-obuv/internal/db"
	"chudo-obuv/internal/handlers"
	"chudo-obuv/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("ошибка конфигурации: %v", err)
	}

	store, err := db.Open(cfg.DSN())
	if err != nil {
		log.Fatalf("ошибка подключения к PostgreSQL: %v", err)
	}
	defer store.Conn.Close()

	app, err := handlers.New(store, web.TemplatesFS, web.StaticFS)
	if err != nil {
		log.Fatalf("ошибка инициализации шаблонов: %v", err)
	}

	mux := http.NewServeMux()
	app.RegisterRoutes(mux)

	addr := ":" + cfg.AppPort
	log.Printf("сервер \"Чудо Обувь\" запущен на http://localhost%s", addr)

	err = http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatalf("ошибка HTTP-сервера: %v", err)
	}
}
```

### ПОЛНЫЙ ЛИСТИНГ `web/embed.go`

```go
package web

import "embed"

// StaticFS содержит CSS, JS, иконку, логотип и изображения товаров.
//
//go:embed static
var StaticFS embed.FS

// TemplatesFS содержит HTML-шаблоны интерфейса приложения.
//
//go:embed templates
var TemplatesFS embed.FS
```

## 3. ЛОГИКА СКИДКИ 25%, ОСТАТКОВ И ПОДСВЕТКИ

### НА ЧЕМ ВАЛЯТСЯ НА ЭКЗАМЕНЕ

1. **Переход через январь в расчете прошлого месяца:** нельзя просто вычитать `month - 1` (в январе получится месяц `0`). В Go используй `time.Date(now.Year(), now.Month(), 1, ...)` и `.AddDate(0, -1, 0)` - это корректно переводит `2027-01-xx` в диапазон `[2026-12-01, 2027-01-01)`.
2. **Ловушка дат в учебном образце "Чудо Обувь":** в `Orders_import.xlsx` заказы датированы `2026-04` и `2026-05`. Если ты запускаешь проект, например, в декабре 2026 года, за ноябрь 2026 заказов нет, поэтому **все 31 модель** получат скидку `25%`. Чтобы проверить ветку без скидки при отладке, добавь тестовый заказ на прошлый календарный месяц (или временно проверь в `models_test.go`!).
3. **Пороги `<=` вместо `<`:**
   - `"много"` при суммарном остатке по всем размерам `> 5`, `"мало"` при `<= 5` (то есть `5` - это `"мало"`, `6` - это `"много"`).
   - Подсветка `#ff8080` при суммарном остатке `<= 3` (то есть `0`, `1`, `2`, `3` подсвечиваются; `4` - нет).
4. **Суммирование по всем размерам:** нельзя брать `quantity` одной строки `stock_items` - нужен `COALESCE(SUM(si.quantity), 0)` с `LEFT JOIN stock_items` и `GROUP BY p.id`.

### ПОЛНЫЙ ЛИСТИНГ `internal/models/models.go`

```go
package models

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	RoleClient  = "Авторизованный пользователь"
	RoleManager = "Менеджер"
	RoleAdmin   = "Администратор"
)

// User описывает авторизованного пользователя системы.
type User struct {
	ID         int
	LastName   string
	FirstName  string
	MiddleName string
	Login      string
	RoleName   string
}

// FullName возвращает полное ФИО пользователя для правого верхнего угла.
func (u User) FullName() string {
	return strings.TrimSpace(fmt.Sprintf("%s %s %s", u.LastName, u.FirstName, u.MiddleName))
}

// IsStaff возвращает true для Менеджера и Администратора.
func (u User) IsStaff() bool {
	return u.RoleName == RoleManager || u.RoleName == RoleAdmin
}

// IsAdmin возвращает true только для Администратора.
func (u User) IsAdmin() bool {
	return u.RoleName == RoleAdmin
}

// Category описывает категорию обуви из справочника.
type Category struct {
	ID   int
	Name string
}

// ProductCard хранит данные модели для карточки каталога.
type ProductCard struct {
	ID              int
	CategoryName    string
	Manufacturer    string
	Name            string
	ImageURL        string
	Composition     string
	BasePrice       float64
	FinalPrice      float64
	HasDiscount     bool
	TotalStock      int
	StockLabel      string
	IsCriticalStock bool
}

// SizeStock описывает размер модели и доступный остаток по нему.
type SizeStock struct {
	SizeID    int
	SizeValue string
	Quantity  int
}

// ProductDetail хранит полные данные модели для формы просмотра.
type ProductDetail struct {
	ID             int
	CategoryName   string
	Subcategory    string
	Manufacturer   string
	Name           string
	ImageURL       string
	Composition    string
	Description    string
	BasePrice      float64
	FinalPrice     float64
	HasDiscount    bool
	AllSizes       []SizeStock
	AvailableSizes []SizeStock
}

// DraftItem хранит позицию черновика заказа до подтверждения.
type DraftItem struct {
	ProductID    int
	ProductName  string
	Manufacturer string
	SizeID       int
	SizeValue    string
	Quantity     int
	MaxStock     int
	UnitPrice    float64
}

// OrderSummary хранит строку списка заказов (Задание 4).
type OrderSummary struct {
	ID         int
	OrderDate  string
	ClientName string
	TotalSum   float64
}

// OrderItemView хранит строку состава конкретного заказа.
type OrderItemView struct {
	ID           int
	ProductName  string
	Manufacturer string
	SizeValue    string
	Quantity     int
	UnitPrice    float64
	LineTotal    float64
}

// OrderDetail хранит полную информацию о заказе и его позициях.
type OrderDetail struct {
	ID         int
	OrderDate  string
	ClientName string
	TotalSum   float64
	Items      []OrderItemView
}

// PreviousCalendarMonth возвращает границы [start, end) прошлого календарного месяца.
func PreviousCalendarMonth(now time.Time) (time.Time, time.Time) {
	// Явное вычисление первого дня месяца через Date корректно переходит с января на декабрь прошлого года.
	currentMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	prevMonthStart := currentMonthStart.AddDate(0, -1, 0)
	return prevMonthStart, currentMonthStart
}

// CalcDiscountPrice применяет скидку 25 процентов, если за прошлый месяц не было заказов.
func CalcDiscountPrice(basePrice float64, hasPrevMonthOrder bool) float64 {
	if hasPrevMonthOrder {
		return math.Round(basePrice*100) / 100
	}
	discounted := basePrice * 0.75
	return math.Round(discounted*100) / 100
}

// StockStatus возвращает текстовый индикатор остатка: "много" (> 5) или "мало" (<= 5).
func StockStatus(totalStock int) string {
	if totalStock > 5 {
		return "много"
	}
	return "мало"
}

// IsCriticalStock возвращает true при критично малом остатке (<= 3), требующем подсветки #ff8080.
func IsCriticalStock(totalStock int) bool {
	return totalStock <= 3
}

// FormatSize убирает лишний хвост ".0" у целых размеров, сохраняя ".5".
func FormatSize(raw string) string {
	return strings.TrimSuffix(raw, ".0")
}

// FormatPrice форматирует сумму в рублях без копеек при целом значении.
func FormatPrice(price float64) string {
	rounded := math.Round(price*100) / 100
	if rounded == math.Trunc(rounded) {
		return fmt.Sprintf("%.0f", rounded)
	}
	return fmt.Sprintf("%.2f", rounded)
}
```

## 4. ЗАПРОС КАТАЛОГА И ОБРАБОТКА ЗАГЛУШКИ КАРТИНКИ

### SQL-ЗАПРОС КАТАЛОГА (В `internal/db/db.go`)

```go
query := fmt.Sprintf(`
	SELECT
		p.id,
		c.name,
		m.name,
		p.name,
		p.image_name,
		p.composition,
		p.price,
		COALESCE(SUM(si.quantity), 0) AS total_stock,
		EXISTS (
			SELECT 1
			FROM order_items oi
			JOIN orders o ON o.id = oi.order_id
			WHERE oi.product_id = p.id
			  AND o.order_date >= $1
			  AND o.order_date < $2
		) AS has_prev_month_order
	FROM products p
	JOIN categories c ON c.id = p.category_id
	JOIN manufacturers m ON m.id = p.manufacturer_id
	LEFT JOIN stock_items si ON si.product_id = p.id
	WHERE %s
	GROUP BY p.id, c.name, m.name
	ORDER BY p.id
`, strings.Join(conditions, " AND "))
```

### ЗАГЛУШКА `picture.png` (ДВОЙНАЯ ЗАЩИТА)

1. На сервере проверяем наличие файла внутри `embed.FS` перед отдачей шаблона:

```go
func (a *App) resolveImageURL(imageName string) string {
	clean := path.Base(strings.TrimSpace(imageName))
	if clean == "" || clean == "." || clean == "/" {
		return "/static/images/picture.png"
	}

	relPath := "static/images/products/" + clean
	_, err := fs.Stat(a.staticFS, relPath)
	if err != nil {
		return "/static/images/picture.png"
	}

	return "/" + relPath
}
```

1. В HTML на теге `<img>` дублируем защиту `onerror="this.src='/static/images/picture.png'"`.

## 5. ВЕРСТКА ПО МАКЕТУ И ГАЙДЛАЙНУ ПРИЛ_3 (БЕЗ ИИ-ДИЗАЙНА)

Требования стиля "Чудо Обувь":

- Шрифт: `Calibri, Arial, sans-serif`.
- Основной фон: `#FFFFFF`.
- Дополнительный фон (шапка, панель фильтров, шапки таблиц): `#D2F6E7`.
- Акцент целевых кнопок: `#70B2AF` с темным читаемым текстом `#111111` и четкой границей `1px solid #467876`.
- Подсветка критичного остатка `<= 3`: `#ff8080` на всей строке карточки.
- Логотип (`Чудо Обувь.png`) в шапке с сохранением пропорций (`height: 44px; width: auto;`) и иконка `.ico` в `<link rel="icon">`.
- Макет карточки: 3 колонки (`140px` картинка | центр: `Производство | Наименование`, `Категория`, `Количество`, `Состав` | `170px` цена). Никаких декоративных теней, градиентов и скруглений.

### ШАБЛОН КАРТОЧКИ `web/templates/_cards.html`

```html
{{define "_cards.html"}}
{{if not .Products}}
    <div class="empty-box">По выбранным условиям модели обуви не найдены.</div>
{{else}}
    <div class="product-list">
        {{range .Products}}
            <a class="product-card{{if .IsCriticalStock}} product-card-critical{{end}}"
               href="{{if $.IsAuthorized}}/products/{{.ID}}{{else}}#{{end}}"
               data-guest="{{if $.IsAuthorized}}0{{else}}1{{end}}">
                <div class="card-img-wrap">
                    <img src="{{.ImageURL}}"
                         alt="{{.Name}}"
                         class="card-img"
                         onerror="this.src='/static/images/picture.png'">
                </div>
                <div class="card-body">
                    <div class="card-title-row">{{.Manufacturer}} | {{.Name}}</div>
                    <div class="card-meta">Категория: {{.CategoryName}}</div>
                    <div class="card-meta">Количество: {{.StockLabel}}</div>
                    <div class="card-meta">Состав: {{.Composition}}</div>
                </div>
                <div class="card-price-wrap">
                    <div class="card-price">{{formatPrice .FinalPrice}} руб.</div>
                    {{if .HasDiscount}}
                        <div class="card-old-price">Без скидки: {{formatPrice .BasePrice}} руб.</div>
                    {{end}}
                </div>
            </a>
        {{end}}
    </div>
{{end}}
{{end}}
```

Полный файл стилей смотри в [style.css](../reference/web/static/css/style.css).

## 6. ЧЕКЛИСТ ЗАДАНИЯ 2 И КОММИТ

Проверь в браузере граничные сценарии:

- В исходных данных "Чудо Обувь" ровно 3 карточки имеют остаток `<= 3` (подсвечены `#ff8080`) и еще 3 имеют остаток `4` (фон белый, статус `"мало"`).
- Если в таблице `products` временно указать несуществующее имя картинки для одной модели, отображается `picture.png`.
- Код отформатирован (`gofmt -l .` пуст), `go vet -mod=vendor ./...` и `go build -mod=vendor ./...` проходят без ошибок.

Пример коммита:

```text
feat(catalog): реализован каркас приложения и каталог со скидкой

- config: добавлено чтение .env и подключение к PostgreSQL
- catalog: реализован расчет скидки 25% и статусов остатков
- ui: сверстана карточка каталога по макету в палитре Прил_3
- проверка: gofmt, go vet, go test и подсветка остатков <= 3 проверены
```

Следующий шаг - [03-TASK3-AUTH-SEARCH-ORDER.md](03-TASK3-AUTH-SEARCH-ORDER.md).
