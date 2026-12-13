package db

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"chudo-obuv/internal/models"
)

// Store инкапсулирует подключение к PostgreSQL и запросы приложения.
type Store struct {
	Conn *sql.DB
}

// ProductFilter задает параметры поиска, фильтрации и сортировки каталога.
type ProductFilter struct {
	Search     string
	CategoryID int
	Sort       string
}

// Open открывает пул подключений через стандартный database/sql и проверяет связь.
func Open(dsn string) (*Store, error) {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия подключения к БД: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = conn.PingContext(ctx)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("БД недоступна при старте: %w", err)
	}

	return &Store{Conn: conn}, nil
}

// FindUserByLogin возвращает пользователя и его роль по логину без пароля.
func (s *Store) FindUserByLogin(ctx context.Context, login string) (models.User, error) {
	query := `
		SELECT u.id, u.last_name, u.first_name, u.middle_name, u.login, r.name
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.login = $1
	`

	var user models.User
	err := s.Conn.QueryRowContext(ctx, query, strings.TrimSpace(login)).Scan(
		&user.ID,
		&user.LastName,
		&user.FirstName,
		&user.MiddleName,
		&user.Login,
		&user.RoleName,
	)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

// ListUsers возвращает список пользователей для выбора клиента при оформлении заказа персоналом.
func (s *Store) ListUsers(ctx context.Context) ([]models.User, error) {
	query := `
		SELECT u.id, u.last_name, u.first_name, u.middle_name, u.login, r.name
		FROM users u
		JOIN roles r ON r.id = u.role_id
		ORDER BY u.last_name, u.first_name, u.middle_name
	`

	rows, err := s.Conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err = rows.Scan(&u.ID, &u.LastName, &u.FirstName, &u.MiddleName, &u.Login, &u.RoleName)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, rows.Err()
}

// ListCategories возвращает все категории из БД для фильтра каталога.
func (s *Store) ListCategories(ctx context.Context) ([]models.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name`

	rows, err := s.Conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Category
	for rows.Next() {
		var item models.Category
		err = rows.Scan(&item.ID, &item.Name)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	return list, rows.Err()
}

// ListProducts загружает каталог товаров, вычисляет скидку 25% и индикаторы остатков.
func (s *Store) ListProducts(ctx context.Context, filter ProductFilter, now time.Time) ([]models.ProductCard, error) {
	prevStart, prevEnd := models.PreviousCalendarMonth(now)
	args := []any{prevStart, prevEnd}
	conditions := []string{"1 = 1"}

	if filter.CategoryID > 0 {
		args = append(args, filter.CategoryID)
		conditions = append(conditions, fmt.Sprintf("p.category_id = $%d", len(args)))
	}

	trimmedSearch := strings.TrimSpace(filter.Search)
	if trimmedSearch != "" {
		args = append(args, "%"+trimmedSearch+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", idx, idx))
	}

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

	rows, err := s.Conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.ProductCard
	for rows.Next() {
		var card models.ProductCard
		var imageName string
		var hasPrevOrder bool

		err = rows.Scan(
			&card.ID,
			&card.CategoryName,
			&card.Manufacturer,
			&card.Name,
			&imageName,
			&card.Composition,
			&card.BasePrice,
			&card.TotalStock,
			&hasPrevOrder,
		)
		if err != nil {
			return nil, err
		}

		card.ImageURL = imageName
		card.FinalPrice = models.CalcDiscountPrice(card.BasePrice, hasPrevOrder)
		card.HasDiscount = !hasPrevOrder
		card.StockLabel = models.StockStatus(card.TotalStock)
		card.IsCriticalStock = models.IsCriticalStock(card.TotalStock)
		products = append(products, card)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	// Сортируем в Go после расчета скидки, чтобы порядок соответствовал итоговой цене на экране.
	if filter.Sort == "price_asc" {
		sort.SliceStable(products, func(i int, j int) bool {
			if products[i].FinalPrice == products[j].FinalPrice {
				return products[i].ID < products[j].ID
			}
			return products[i].FinalPrice < products[j].FinalPrice
		})
	} else if filter.Sort == "price_desc" {
		sort.SliceStable(products, func(i int, j int) bool {
			if products[i].FinalPrice == products[j].FinalPrice {
				return products[i].ID < products[j].ID
			}
			return products[i].FinalPrice > products[j].FinalPrice
		})
	}

	return products, nil
}

// GetProductDetail загружает полную карточку товара, размерный ряд и доступные остатки.
func (s *Store) GetProductDetail(ctx context.Context, productID int, now time.Time) (models.ProductDetail, error) {
	prevStart, prevEnd := models.PreviousCalendarMonth(now)
	query := `
		SELECT
			p.id,
			c.name,
			sc.name,
			m.name,
			p.name,
			p.image_name,
			p.composition,
			p.description,
			p.price,
			EXISTS (
				SELECT 1
				FROM order_items oi
				JOIN orders o ON o.id = oi.order_id
				WHERE oi.product_id = p.id
				  AND o.order_date >= $2
				  AND o.order_date < $3
			) AS has_prev_month_order
		FROM products p
		JOIN categories c ON c.id = p.category_id
		JOIN subcategories sc ON sc.id = p.subcategory_id
		JOIN manufacturers m ON m.id = p.manufacturer_id
		WHERE p.id = $1
	`

	var detail models.ProductDetail
	var hasPrevOrder bool

	err := s.Conn.QueryRowContext(ctx, query, productID, prevStart, prevEnd).Scan(
		&detail.ID,
		&detail.CategoryName,
		&detail.Subcategory,
		&detail.Manufacturer,
		&detail.Name,
		&detail.ImageURL,
		&detail.Composition,
		&detail.Description,
		&detail.BasePrice,
		&hasPrevOrder,
	)
	if err != nil {
		return models.ProductDetail{}, err
	}

	detail.FinalPrice = models.CalcDiscountPrice(detail.BasePrice, hasPrevOrder)
	detail.HasDiscount = !hasPrevOrder

	sizesQuery := `
		SELECT s.id, s.value::text, si.quantity
		FROM stock_items si
		JOIN sizes s ON s.id = si.size_id
		WHERE si.product_id = $1
		ORDER BY s.value ASC
	`

	rows, err := s.Conn.QueryContext(ctx, sizesQuery, productID)
	if err != nil {
		return models.ProductDetail{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var sz models.SizeStock
		var rawSize string
		err = rows.Scan(&sz.SizeID, &rawSize, &sz.Quantity)
		if err != nil {
			return models.ProductDetail{}, err
		}
		sz.SizeValue = models.FormatSize(rawSize)
		detail.AllSizes = append(detail.AllSizes, sz)
		if sz.Quantity > 0 {
			detail.AvailableSizes = append(detail.AvailableSizes, sz)
		}
	}

	return detail, rows.Err()
}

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

// ListOrders возвращает список заказов с датой, ФИО клиента и итоговой суммой.
func (s *Store) ListOrders(ctx context.Context) ([]models.OrderSummary, error) {
	query := `
		SELECT
			o.id,
			TO_CHAR(o.order_date, 'YYYY-MM-DD') AS order_date,
			u.last_name || ' ' || u.first_name || ' ' || u.middle_name AS client_name,
			COALESCE(SUM(oi.quantity * oi.unit_price), 0) AS total_sum
		FROM orders o
		JOIN users u ON u.id = o.user_id
		LEFT JOIN order_items oi ON oi.order_id = o.id
		GROUP BY o.id, o.order_date, u.last_name, u.first_name, u.middle_name
		ORDER BY o.order_date DESC, o.id DESC
	`

	rows, err := s.Conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.OrderSummary
	for rows.Next() {
		var item models.OrderSummary
		err = rows.Scan(&item.ID, &item.OrderDate, &item.ClientName, &item.TotalSum)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	return list, rows.Err()
}

// GetOrderDetail возвращает заказ и все его позиции с итоговой суммой.
func (s *Store) GetOrderDetail(ctx context.Context, orderID int) (models.OrderDetail, error) {
	headerQuery := `
		SELECT
			o.id,
			TO_CHAR(o.order_date, 'YYYY-MM-DD'),
			u.last_name || ' ' || u.first_name || ' ' || u.middle_name
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE o.id = $1
	`

	var detail models.OrderDetail
	err := s.Conn.QueryRowContext(ctx, headerQuery, orderID).Scan(
		&detail.ID,
		&detail.OrderDate,
		&detail.ClientName,
	)
	if err != nil {
		return models.OrderDetail{}, err
	}

	itemsQuery := `
		SELECT
			oi.id,
			p.name,
			m.name,
			s.value::text,
			oi.quantity,
			oi.unit_price,
			(oi.quantity * oi.unit_price) AS line_total
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		JOIN manufacturers m ON m.id = p.manufacturer_id
		JOIN sizes s ON s.id = oi.size_id
		WHERE oi.order_id = $1
		ORDER BY oi.id
	`

	rows, err := s.Conn.QueryContext(ctx, itemsQuery, orderID)
	if err != nil {
		return models.OrderDetail{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var row models.OrderItemView
		var rawSize string
		err = rows.Scan(
			&row.ID,
			&row.ProductName,
			&row.Manufacturer,
			&rawSize,
			&row.Quantity,
			&row.UnitPrice,
			&row.LineTotal,
		)
		if err != nil {
			return models.OrderDetail{}, err
		}
		row.SizeValue = models.FormatSize(rawSize)
		detail.TotalSum += row.LineTotal
		detail.Items = append(detail.Items, row)
	}

	return detail, rows.Err()
}

// UpdateOrderDate обновляет дату заказа (вызывается только после проверки роли Администратора).
func (s *Store) UpdateOrderDate(ctx context.Context, orderID int, orderDate time.Time) error {
	query := `UPDATE orders SET order_date = $1 WHERE id = $2`
	res, err := s.Conn.ExecContext(ctx, query, orderDate.Format("2006-01-02"), orderID)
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

	return nil
}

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
