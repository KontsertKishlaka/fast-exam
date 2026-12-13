# МЕТОДИЧКА 03. ЗАДАНИЕ 3 - АВТОРИЗАЦИЯ, ЖИВОЙ ПОИСК И ЗАКАЗ

Задание 3 оценивается до `25.00` баллов (ориентир времени - `60` минут). На этом этапе добавляются вход по логину без пароля, гостевой режим, последовательная навигация с кнопкой `"Назад"`, 3 типа модальных окон, живой поиск/фильтр/сортировка, карточка товара по одному клику и транзакционное оформление заказа.

## 1. АВТОРИЗАЦИЯ, СЕССИЯ И НАВИГАЦИЯ

### КЛЮЧЕВЫЕ ПРАВИЛА КИМ

- Вход выполняется **только по логину** из таблицы `users` (без пароля).
- После авторизации в **правом верхнем углу** выводится полное `ФИО` пользователя.
- На каждой странице есть осмысленный `<title>`, заголовок экрана и кнопка `"Назад"`.
- Гость видит каталог, но не видит фильтров/поиска/сортировки и при клике по товару получает понятное сообщение о необходимости авторизации.

### КАК УСТРОЕНА СЕССИЯ В GO (БЕЗ ЛИШНИХ ЗАВИСИМОСТЕЙ)

Хранить роль прямо в открытом cookie опасно и некорректно: пользователь может подменить cookie. В эталоне cookie `session_id` хранит только случайный 32-символьный hex-идентификатор (`crypto/rand`), а сам объект пользователя (`User`) и черновик заказа (`Draft`) лежат в памяти сервера под `sync.Mutex`.

```go
func (a *App) getOrCreateSession(w http.ResponseWriter, r *http.Request) (string, *sessionData) {
	var sid string
	cookie, err := r.Cookie("session_id")
	if err == nil && cookie.Value != "" {
		sid = cookie.Value
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if sid != "" {
		sess, ok := a.sessions[sid]
		if ok {
			return sid, sess
		}
	}

	sid = newSessionID()
	sess := &sessionData{}
	a.sessions[sid] = sess

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return sid, sess
}
```

### ОБРАБОТЧИКИ ВХОДА И КАТАЛОГА (`internal/handlers/handlers.go`)

```go
func (a *App) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	_, sess := a.getOrCreateSession(w, r)

	err := r.ParseForm()
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Не удалось прочитать форму входа. Повторите попытку.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	login := strings.TrimSpace(r.FormValue("login"))
	if login == "" {
		a.setFlash(sess, "error", "Ошибка", "Введите логин пользователя из списка системы, например isivanov или asidorova.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := a.store.FindUserByLogin(r.Context(), login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.setFlash(sess, "error", "Ошибка", "Пользователь с таким логином не найден. Проверьте написание логина и попробуйте снова.")
		} else {
			a.setFlash(sess, "error", "Ошибка", "Сбой обращения к базе данных при проверке логина.")
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	a.mu.Lock()
	sess.User = &user
	sess.Draft = nil
	a.mu.Unlock()

	a.setFlash(sess, "info", "Информация", "Вы вошли в систему как "+user.FullName()+" ("+user.RoleName+").")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
```

Полные листинги обработчиков карточки, черновика заказа (`handleProductDetail`, `handleCartAdd`, `handleCartConfirm`, `handleCartCancel`), а также всех HTML-шаблонов находятся в [handlers.go](../reference/internal/handlers/handlers.go) и [templates](../reference/web/templates/).

## 2. ЖИВОЙ ПОИСК, ФИЛЬТР И СОРТИРОВКА БЕЗ КНОПКИ "НАЙТИ"

### ТРЕБОВАНИЯ КИМ И ТИПИЧНЫЕ ОШИБКИ

1. Поиск идет по **наименованию И описанию** товара (`p.name ILIKE $N OR p.description ILIKE $N`).
2. Выпадающий список категорий загружается из БД, первый пункт - `"Все категории"` (`value="0"`).
3. Сортировка по цене (`price_asc`, `price_desc`) **сохраняется** при изменении поиска или категории и учитывает **итоговую цену со скидкой**.
4. Гость не должен обходить запрет через URL `/catalog/items?q=...`: на сервере при `sess.User == nil` параметры фильтра принудительно сбрасываются.

### КЛИЕНТСКИЙ JS (`web/static/js/app.js` - ФРАГМЕНТ ПОИСКА)

```javascript
function loadCatalog() {
    if (!catalogContainer) {
        return;
    }
    const params = new URLSearchParams();
    if (searchInput && searchInput.value.trim() !== "") {
        params.set("q", searchInput.value.trim());
    }
    if (categorySelect && categorySelect.value !== "0") {
        params.set("category", categorySelect.value);
    }
    if (sortSelect && sortSelect.value !== "") {
        params.set("sort", sortSelect.value);
    }

    const url = "/catalog/items?" + params.toString();
    fetch(url)
        .then(function (resp) {
            if (!resp.ok) {
                throw new Error("Не удалось обновить список товаров");
            }
            return resp.text();
        })
        .then(function (html) {
            catalogContainer.innerHTML = html;
            bindGuestCardClicks();
        })
        .catch(function (err) {
            showModal("error", "Ошибка", err.message);
        });
}
```

Обрати внимание: функция `loadCatalog()` каждый раз считывает все три поля (`searchInput`, `categorySelect`, `sortSelect`), поэтому сортировка никогда не сбрасывается при вводе текста или смене категории.

## 3. ТРИ ТИПА МОДАЛЬНЫХ ОКОН И ВАЛИДАЦИЯ ВВОДА

КИМ требует окна трех типов (`Ошибка`, `Предупреждение`, `Информация`) с заголовком, пиктограммой (иконкой) и полезным текстом с порядком исправления, а также блокировку некорректного ввода и подтверждение необратимых действий.

В эталоне используется нативный HTML `<dialog id="appModal">` в `web/templates/_modals.html`:

- Сервер после `POST` может передать `FlashMessage` (`error`, `warning`, `info`), и страница сразу откроет диалог с нужной иконкой.
- Клиентский JS перед отправкой формы проверяет пустой логин, нецелое/отрицательное количество или превышение остатка, а для удаления и отмены заказа показывает `"Предупреждение"` с кнопками `"Подтвердить"` и `"Отмена"`.

Полный листинг `web/templates/_modals.html` и `web/static/js/app.js` смотри в папке `reference/`.

## 4. КАРТОЧКА ТОВАРА И ТРАНЗАКЦИОННОЕ ОФОРМЛЕНИЕ ЗАКАЗА

### ОСОБЕННОСТИ КАРТОЧКИ ТОВАРА (`GET /products/{id}`)

- Открывается по **одинарному клику** на карточку каталога (`<a class="product-card" href="/products/...">`).
- Загружает актуальные данные из БД на момент открытия (включая `AllSizes` - полный размерный ряд модели, и `AvailableSizes` - только размеры с остатком `> 0`, чтобы нельзя было выбрать размер с нулевым остатком).
- Можно добавить несколько позиций разных моделей/размеров в черновик заказа, изменить количество, убрать позицию или **отказаться от заказа на любом этапе** (`POST /cart/cancel`) без изменения таблицы `stock_items`.

### ПОЧЕМУ ОФОРМЛЕНИЕ ЗАКАЗА ДОЛЖНО БЫТЬ В ТРАНЗАКЦИИ С `FOR UPDATE`

Если два пользователя или два окна одновременно покупают последнюю пару, обычная проверка `SELECT quantity` до `UPDATE` приведет к уходу остатка в минус или падению по `CHECK (quantity >= 0)`. Правильный паттерн:

1. Отсортировать позиции заказа по `(ProductID, SizeID)` - защита от deadlock.
2. Открыть транзакцию `BeginTx` и заблокировать строки склада `SELECT ... FOR UPDATE OF si`.
3. Проверить `item.Quantity <= available`.
4. Вычислить актуальную `unit_price` (со скидкой или без) на сервере внутри транзакции.
5. Вставить `orders`, вставить `order_items`, уменьшить `stock_items`.
6. Выполнить `tx.Commit()`.

### ПОЛНЫЙ ЛИСТИНГ `CreateOrder` ИЗ `internal/db/db.go`

```go
// CreateOrder атомарно проверяет и списывает остатки в транзакции с блокировкой FOR UPDATE.
func (s *Store) CreateOrder(ctx context.Context, userID int, orderDate time.Time, items []models.DraftItem, now time.Time) (int, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("нельзя оформить пустой заказ")
	}

	sortedItems := make([]models.DraftItem, len(items))
	copy(sortedItems, items)
	// Упорядочиваем блокировки по (product_id, size_id), чтобы исключить взаимную блокировку транзакций.
	sort.Slice(sortedItems, func(i int, j int) bool {
		if sortedItems[i].ProductID == sortedItems[j].ProductID {
			return sortedItems[i].SizeID < sortedItems[j].SizeID
		}
		return sortedItems[i].ProductID < sortedItems[j].ProductID
	})

	tx, err := s.Conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	prevStart, prevEnd := models.PreviousCalendarMonth(now)
	unitPrices := make([]float64, len(sortedItems))

	for i, item := range sortedItems {
		if item.Quantity <= 0 {
			return 0, fmt.Errorf("количество для товара \"%s\" должно быть больше нуля", item.ProductName)
		}

		lockQuery := `
			SELECT
				si.quantity,
				p.price,
				p.name,
				s.value::text,
				EXISTS (
					SELECT 1
					FROM order_items oi
					JOIN orders o ON o.id = oi.order_id
					WHERE oi.product_id = p.id
					  AND o.order_date >= $3
					  AND o.order_date < $4
				)
			FROM stock_items si
			JOIN products p ON p.id = si.product_id
			JOIN sizes s ON s.id = si.size_id
			WHERE si.product_id = $1 AND si.size_id = $2
			FOR UPDATE OF si
		`

		var available int
		var basePrice float64
		var prodName string
		var rawSize string
		var hasPrevOrder bool

		err = tx.QueryRowContext(ctx, lockQuery, item.ProductID, item.SizeID, prevStart, prevEnd).Scan(
			&available,
			&basePrice,
			&prodName,
			&rawSize,
			&hasPrevOrder,
		)
		if err != nil {
			return 0, fmt.Errorf("позиция \"%s\" (размер %s) не найдена на складе", item.ProductName, item.SizeValue)
		}

		if item.Quantity > available {
			return 0, fmt.Errorf(
				"недостаточно остатков для \"%s\" (размер %s): доступно %d, запрошено %d",
				prodName,
				models.FormatSize(rawSize),
				available,
				item.Quantity,
			)
		}

		// Цену считаем на сервере внутри транзакции, не доверяя переданному клиентом значению.
		unitPrices[i] = models.CalcDiscountPrice(basePrice, hasPrevOrder)
	}

	var orderID int
	insertOrderQuery := `INSERT INTO orders (user_id, order_date) VALUES ($1, $2) RETURNING id`
	err = tx.QueryRowContext(ctx, insertOrderQuery, userID, orderDate.Format("2006-01-02")).Scan(&orderID)
	if err != nil {
		return 0, err
	}

	insertItemQuery := `
		INSERT INTO order_items (order_id, product_id, size_id, quantity, unit_price)
		VALUES ($1, $2, $3, $4, $5)
	`
	updateStockQuery := `
		UPDATE stock_items
		SET quantity = quantity - $1
		WHERE product_id = $2 AND size_id = $3
	`

	for i, item := range sortedItems {
		_, err = tx.ExecContext(ctx, insertItemQuery, orderID, item.ProductID, item.SizeID, item.Quantity, unitPrices[i])
		if err != nil {
			return 0, err
		}

		_, err = tx.ExecContext(ctx, updateStockQuery, item.Quantity, item.ProductID, item.SizeID)
		if err != nil {
			return 0, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	return orderID, nil
}
```

## 5. ЧЕКЛИСТ ЗАДАНИЯ 3 И КОММИТ

Проверь руками в браузере все граничные сценарии:

1. Вход под `asidorova` -> ФИО `Сидорова Анна Дмитриевна` в правом верхнем углу.
2. Попробуй ввести несуществующий логин или пустую строку -> окно `"Ошибка"` с понятным текстом.
3. Выбери сортировку "По возрастанию цены", затем введи строку поиска и выбери категорию -> сортировка сохраняется, кнопка "Найти" не нужна.
4. Открой модель с остатком `4` пары (например, модель из списка с `total_stock = 4`), закажи `1` пару -> вернись в каталог: модель сразу должна стать `"мало"` и подсветиться `#ff8080` (остаток стал `3`)!
5. Попробуй ввести `-1` или больше остатка -> ввод блокируется с окном `"Ошибка"`.
6. Нажми "Отказаться от заказа" -> подтверди в `"Предупреждении"` -> остатки в БД не изменились.

Рекомендуется два атомарных коммита (или один на auth/search и один на orders):

```text
feat(auth): добавлена авторизация по логину и живой фильтр каталога

- auth: реализован вход без пароля, гостевой режим и вывод ФИО
- catalog: добавлен совместный поиск, фильтр и сортировка без кнопки
- ui: добавлены модальные окна трех типов и кнопка Назад
- проверка: gofmt, go vet, go build и сохранение сортировки проверены
```

```text
feat(orders): реализована карточка товара и оформление заказа

- orders: добавлена загрузка размерного ряда и проверка остатков
- db: списание остатков обернуто в транзакцию с блокировкой FOR UPDATE
- ui: реализован отказ от заказа и мгновенное обновление каталога
- проверка: пересчет остатка с 4 на 3 и подсветка #ff8080 проверены
```

Следующий шаг - [04-TASK4-ADMIN-AND-SUBMISSION.md](04-TASK4-ADMIN-AND-SUBMISSION.md).
