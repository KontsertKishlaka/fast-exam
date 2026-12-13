package models

import (
	"testing"
	"time"
)

func TestPreviousCalendarMonthYearBoundary(t *testing.T) {
	jan := time.Date(2027, time.January, 15, 12, 0, 0, 0, time.UTC)
	start, end := PreviousCalendarMonth(jan)

	wantStart := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)

	if !start.Equal(wantStart) || !end.Equal(wantEnd) {
		t.Fatalf("ожидался диапазон [%v, %v), получено [%v, %v)", wantStart, wantEnd, start, end)
	}
}

func TestCalcDiscountPrice(t *testing.T) {
	discounted := CalcDiscountPrice(2000, false)
	if discounted != 1500 {
		t.Fatalf("ожидалась цена 1500 со скидкой 25%%, получено %v", discounted)
	}

	full := CalcDiscountPrice(2000, true)
	if full != 2000 {
		t.Fatalf("ожидалась полная цена 2000 при наличии заказа в прошлом месяце, получено %v", full)
	}
}

func TestStockThresholds(t *testing.T) {
	if StockStatus(5) != "мало" {
		t.Fatalf("для остатка 5 ожидается статус \"мало\"")
	}
	if StockStatus(6) != "много" {
		t.Fatalf("для остатка 6 ожидается статус \"много\"")
	}
	if !IsCriticalStock(3) || !IsCriticalStock(0) {
		t.Fatalf("для остатков 3 и 0 требуется подсветка #ff8080")
	}
	if IsCriticalStock(4) {
		t.Fatalf("для остатка 4 критичная подсветка не нужна")
	}
}
