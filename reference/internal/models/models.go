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
