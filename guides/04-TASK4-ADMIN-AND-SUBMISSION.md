# МЕТОДИЧКА 04. ЗАДАНИЕ 4 - МЕНЕДЖЕР, АДМИНИСТРАТОР И СДАЧА

Задание 4 оценивается до `25.00` баллов (ориентир времени - `60` минут). На этом этапе добавляется управление заказами для Менеджера и Администратора, строгое разграничение прав редактирования на сервере, сборка финального бинарника, выгрузка итогового дампа БД и оформление `README.md`.

## 1. МАТРИЦА ДОСТУПА И ЗАЩИТА НА СЕРВЕРЕ

| Действие | Гость | Клиент | Менеджер | Администратор |
| --- | --- | --- | --- | --- |
| Просмотр списка и состава заказов | Нет | Нет | Да | Да |
| Добавление нового заказа | Нет | Свой | Любого клиента | Любого клиента |
| Удаление существующего заказа | Нет | Нет | Да | Да |
| Редактирование даты и удаление позиций | Нет | Нет | **Нет** | **Да** |

### НА ЧЕМ ВАЛЯТСЯ НА ЭКЗАМЕНЕ

- **Скрыли кнопки только в HTML, но не закрыли на сервере:** если Менеджер (или клиент) отправит `POST /orders/1/date` или `POST /orders/1/items/1/delete` напрямую, сервер обязан вернуть `403 Forbidden`.
- **Нет пересчета остатков при удалении заказа или позиции:** при удалении заказа или строки заказа списанное количество должно вернуться в `stock_items` внутри транзакции, а каталог и список заказов - обновиться сразу.
- **Не хватает поля в составе заказа:** по КИМ в составе заказа обязательно выводятся наименование товара, **производство**, размер, количество, цена за единицу и **итоговая сумма по заказу**.

## 2. КОД РАБОТЫ С ЗАКАЗАМИ И ВОЗВРАТА ОСТАТКОВ

### SQL И ТРАНЗАКЦИИ В `internal/db/db.go`

Обрати внимание на важный нюанс `database/sql` + `pgx`: внутри одной транзакции `*sql.Tx` держит одно соединение с БД. Пока `rows` от `QueryContext` не закрыты, нельзя вызывать `ExecContext` в этой же транзакции. Поэтому в `DeleteOrder` мы сначала вычитываем позиции в срез, закрываем `rows.Close()`, а потом возвращаем остатки.

```go
// DeleteOrderItem удаляет позицию из заказа и возвращает списанные пары на остаток.
func (s *Store) DeleteOrderItem(ctx context.Context, orderID int, itemID int) error {
	tx, err := s.Conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var productID int
	var sizeID int
	var qty int

	selectQuery := `
		SELECT product_id, size_id, quantity
		FROM order_items
		WHERE id = $1 AND order_id = $2
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, selectQuery, itemID, orderID).Scan(&productID, &sizeID, &qty)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM order_items WHERE id = $1`, itemID)
	if err != nil {
		return err
	}

	err = restoreStockTx(ctx, tx, productID, sizeID, qty)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteOrder удаляет заказ целиком с возвратом всех его позиций на склад.
func (s *Store) DeleteOrder(ctx context.Context, orderID int) error {
	tx, err := s.Conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	type stockDelta struct {
		productID int
		sizeID    int
		quantity  int
	}

	rows, err := tx.QueryContext(
		ctx,
		`SELECT product_id, size_id, quantity FROM order_items WHERE order_id = $1 FOR UPDATE`,
		orderID,
	)
	if err != nil {
		return err
	}

	var itemsToRestore []stockDelta
	for rows.Next() {
		var d stockDelta
		err = rows.Scan(&d.productID, &d.sizeID, &d.quantity)
		if err != nil {
			rows.Close()
			return err
		}
		itemsToRestore = append(itemsToRestore, d)
	}
	err = rows.Err()
	// Закрываем rows до выполнения ExecContext внутри той же транзакции, чтобы не занять соединение.
	rows.Close()
	if err != nil {
		return err
	}

	for _, d := range itemsToRestore {
		err = restoreStockTx(ctx, tx, d.productID, d.sizeID, d.quantity)
		if err != nil {
			return err
		}
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return tx.Commit()
}

func restoreStockTx(ctx context.Context, tx *sql.Tx, productID int, sizeID int, qty int) error {
	query := `
		INSERT INTO stock_items (product_id, size_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (product_id, size_id)
		DO UPDATE SET quantity = stock_items.quantity + EXCLUDED.quantity
	`
	_, err := tx.ExecContext(ctx, query, productID, sizeID, qty)
	return err
}
```

### ПРОВЕРКА ПРАВ В ОБРАБОТЧИКАХ `internal/handlers/handlers.go`

```go
func (a *App) handleOrderDateUpdate(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/orders")
	// Редактирование заказа разрешено строго Администратору даже при прямом POST-запросе.
	if base.User == nil || !base.User.IsAdmin() {
		http.Error(w, "Доступ запрещен: изменение заказа разрешено только Администратору", http.StatusForbidden)
		return
	}

	orderID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || orderID <= 0 {
		http.Redirect(w, r, "/orders", http.StatusSeeOther)
		return
	}
	backURL := "/orders/" + strconv.Itoa(orderID)

	_ = r.ParseForm()
	orderDate, err := time.Parse("2006-01-02", r.FormValue("order_date"))
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Неверный формат даты заказа. Выберите корректную дату в календаре.")
		http.Redirect(w, r, backURL, http.StatusSeeOther)
		return
	}

	err = a.store.UpdateOrderDate(r.Context(), orderID, orderDate)
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Не удалось обновить дату заказа.")
		http.Redirect(w, r, backURL, http.StatusSeeOther)
		return
	}

	a.setFlash(sess, "info", "Информация", "Дата заказа №"+strconv.Itoa(orderID)+" обновлена.")
	http.Redirect(w, r, backURL, http.StatusSeeOther)
}
```

Полный листинг всех обработчиков (`handleOrdersList`, `handleOrderDetail`, `handleOrderDelete`, `handleOrderItemDelete`) и шаблонов `orders.html`, `order_detail.html` смотри в `reference/`.

## 3. ПОЛНАЯ ПРОГОНКА СЦЕНАРИЕВ ПЕРЕД СДАЧЕЙ

Проверь под тремя учетными записями:

1. **`asidorova` (Авторизованный пользователь):**
   - Кнопки `"Заказы"` в шапке нет; прямой переход на `/orders` возвращает `403`.
2. **`papetrov` (Менеджер):**
   - Видит `"Заказы"`, открывает состав любого заказа (наименование + производство, размер, количество, цена, итог).
   - Может нажать `"Добавить заказ"` -> найти модель в каталоге по наименованию -> выбрать размер и количество -> оформить заказ для любого клиента.
   - Может удалить заказ (с окном `"Предупреждение"` и возвратом остатков).
   - **Не видит** полей изменения даты и кнопок `"Удалить позицию"`.
3. **`isivanov` (Администратор):**
   - Видит все функции Менеджера + может менять дату заказа и удалять отдельные позиции.
   - После удаления позиции итоговая сумма заказа пересчитывается сразу, а остаток в каталоге увеличивается.

## 4. СБОРКА И АРТЕФАКТЫ СДАЧИ В РЕПОЗИТОРИЙ

Перед финальным коммитом проверь комплектность проекта (на экзамене по КИМ):

1. Открытая структура исходников (не архив!).
2. Собранный исполняемый файл:
   - На Linux Ubuntu: `go build -mod=vendor -o chudo-obuv ./cmd/app`
   - На Windows (если тренируешься дома): `go build -mod=vendor -o chudo-obuv.exe ./cmd/app`
   - Важно: на учебном репозитории `*.exe` обычно в `.gitignore`, но на **экзамене** (в последние 10 минут) бинарник обязательно должен быть в репозитории сдачи (иначе минус баллы за комплектность!).
3. Актуальный дамп БД `sql/schema_and_data.sql` (`CREATE TABLE` + `INSERT`) после всех проверок.
4. ER-диаграмма `docs/er_diagram.pdf` без типов данных.
5. Графические ресурсы (логотип, иконка, картинки товаров, `picture.png`) - уже вшиты через `embed`, но лежат и открыто в `web/static/images/`.
6. Конкретный `README.md` в корне: перечисли реализованные модули, роли, логины и команды запуска (без воды и общих фраз).

### ФИНАЛЬНЫЙ КОММИТ ЗАДАНИЯ 4

```bash
gofmt -w .
gofmt -l .
go vet -mod=vendor ./...
go build -mod=vendor -o chudo-obuv ./cmd/app
```

Пример сообщения коммита:

```text
feat(admin): реализовано управление заказами и финальная сборка

- admin: добавлены список и состав заказов для Менеджера и Админа
- auth: редактирование даты и позиций закрыто на сервере (403)
- docs: обновлены README.md и финальный дамп sql/schema_and_data.sql
- проверка: gofmt, go vet, go build и права ролей проверены
```

Финальный чеклист экзамена и адаптация под новую предметную область - в [05-EXAM-INVARIANTS-AND-CHECKLIST.md](05-EXAM-INVARIANTS-AND-CHECKLIST.md).
