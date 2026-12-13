package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"chudo-obuv/internal/db"
	"chudo-obuv/internal/models"
)

// FlashMessage описывает модальное уведомление трех типов (error, warning, info).
type FlashMessage struct {
	Type  string
	Title string
	Text  string
}

type sessionData struct {
	User  *models.User
	Draft []models.DraftItem
	Flash *FlashMessage
}

// App хранит зависимости HTTP-обработчиков и потокобезопасное хранилище сессий.
type App struct {
	store     *db.Store
	templates *template.Template
	staticFS  fs.FS
	mu        sync.Mutex
	sessions  map[string]*sessionData
}

// BaseView содержит общие данные для шапки и модальных окон любой страницы.
type BaseView struct {
	Title      string
	PageHeader string
	User       *models.User
	DraftCount int
	BackURL    string
	Flash      *FlashMessage
}

// CardsView передается в шаблон списка карточек товаров.
type CardsView struct {
	Products     []models.ProductCard
	IsAuthorized bool
}

// CatalogView передается в шаблон каталога товаров.
type CatalogView struct {
	BaseView
	Cards      CardsView
	Categories []models.Category
	Filter     db.ProductFilter
}

// ProductView передается в шаблон карточки товара.
type ProductView struct {
	BaseView
	Product models.ProductDetail
}

// CartView передается в шаблон оформления и подтверждения заказа.
type CartView struct {
	BaseView
	Items           []models.DraftItem
	TotalSum        float64
	Clients         []models.User
	SelectedClient  int
	DefaultDateISO  string
	CanSelectClient bool
}

// OrdersView передается в шаблон списка заказов.
type OrdersView struct {
	BaseView
	Orders []models.OrderSummary
}

// OrderDetailView передается в шаблон состава заказа.
type OrderDetailView struct {
	BaseView
	Order   models.OrderDetail
	CanEdit bool
}

// New инициализирует обработчики, парсит шаблоны и подготавливает функции форматирования.
func New(store *db.Store, templatesFS fs.FS, staticFS fs.FS) (*App, error) {
	funcMap := template.FuncMap{
		"formatPrice": models.FormatPrice,
		"mul": func(a int, b float64) float64 {
			return float64(a) * b
		},
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}

	app := &App{
		store:     store,
		templates: tmpl,
		staticFS:  staticFS,
		sessions:  make(map[string]*sessionData),
	}
	return app, nil
}

// RegisterRoutes регистрирует все маршруты приложения на стандартном ServeMux.
func (a *App) RegisterRoutes(mux *http.ServeMux) {
	fileServer := http.FileServerFS(a.staticFS)
	mux.Handle("GET /static/", fileServer)

	mux.HandleFunc("GET /{$}", a.handleCatalog)
	mux.HandleFunc("GET /catalog/items", a.handleCatalogPartial)

	mux.HandleFunc("GET /login", a.handleLoginPage)
	mux.HandleFunc("POST /login", a.handleLoginSubmit)
	mux.HandleFunc("POST /guest", a.handleGuest)
	mux.HandleFunc("POST /logout", a.handleLogout)

	mux.HandleFunc("GET /products/{id}", a.handleProductDetail)

	mux.HandleFunc("POST /cart/add", a.handleCartAdd)
	mux.HandleFunc("GET /cart", a.handleCartPage)
	mux.HandleFunc("POST /cart/update", a.handleCartUpdate)
	mux.HandleFunc("POST /cart/remove", a.handleCartRemove)
	mux.HandleFunc("POST /cart/cancel", a.handleCartCancel)
	mux.HandleFunc("POST /cart/confirm", a.handleCartConfirm)

	mux.HandleFunc("GET /orders", a.handleOrdersList)
	mux.HandleFunc("GET /orders/{id}", a.handleOrderDetail)
	mux.HandleFunc("POST /orders/{id}/delete", a.handleOrderDelete)
	mux.HandleFunc("POST /orders/{id}/date", a.handleOrderDateUpdate)
	mux.HandleFunc("POST /orders/{id}/items/{itemId}/delete", a.handleOrderItemDelete)
}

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

func newSessionID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func (a *App) baseView(w http.ResponseWriter, r *http.Request, title string, pageHeader string, backURL string) (BaseView, *sessionData) {
	_, sess := a.getOrCreateSession(w, r)

	a.mu.Lock()
	var userCopy *models.User
	if sess.User != nil {
		u := *sess.User
		userCopy = &u
	}
	draftCount := 0
	for _, item := range sess.Draft {
		draftCount += item.Quantity
	}
	flash := sess.Flash
	sess.Flash = nil
	a.mu.Unlock()

	view := BaseView{
		Title:      title,
		PageHeader: pageHeader,
		User:       userCopy,
		DraftCount: draftCount,
		BackURL:    backURL,
		Flash:      flash,
	}
	return view, sess
}

func (a *App) setFlash(sess *sessionData, kind string, title string, text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	sess.Flash = &FlashMessage{
		Type:  kind,
		Title: title,
		Text:  text,
	}
}

func (a *App) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := a.templates.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, "ошибка отображения шаблона", http.StatusInternalServerError)
	}
}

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

func (a *App) handleCatalog(w http.ResponseWriter, r *http.Request) {
	base, _ := a.baseView(w, r, "Чудо Обувь - Каталог товаров", "Каталог товаров", "")

	filter := db.ProductFilter{}
	if base.User != nil {
		filter = parseFilter(r)
	}

	products, err := a.store.ListProducts(r.Context(), filter, time.Now())
	if err != nil {
		http.Error(w, "ошибка загрузки каталога", http.StatusInternalServerError)
		return
	}
	for i := range products {
		products[i].ImageURL = a.resolveImageURL(products[i].ImageURL)
	}

	categories, err := a.store.ListCategories(r.Context())
	if err != nil {
		http.Error(w, "ошибка загрузки категорий", http.StatusInternalServerError)
		return
	}

	view := CatalogView{
		BaseView: base,
		Cards: CardsView{
			Products:     products,
			IsAuthorized: base.User != nil,
		},
		Categories: categories,
		Filter:     filter,
	}
	a.render(w, "catalog.html", view)
}

func (a *App) handleCatalogPartial(w http.ResponseWriter, r *http.Request) {
	_, sess := a.getOrCreateSession(w, r)

	a.mu.Lock()
	isAuthorized := sess.User != nil
	a.mu.Unlock()

	filter := db.ProductFilter{}
	if isAuthorized {
		filter = parseFilter(r)
	}

	products, err := a.store.ListProducts(r.Context(), filter, time.Now())
	if err != nil {
		http.Error(w, "ошибка обновления списка", http.StatusInternalServerError)
		return
	}
	for i := range products {
		products[i].ImageURL = a.resolveImageURL(products[i].ImageURL)
	}

	data := CardsView{
		Products:     products,
		IsAuthorized: isAuthorized,
	}
	a.render(w, "_cards.html", data)
}

func parseFilter(r *http.Request) db.ProductFilter {
	q := r.URL.Query()
	catID, err := strconv.Atoi(q.Get("category"))
	if err != nil || catID < 0 {
		catID = 0
	}

	sortVal := q.Get("sort")
	if sortVal != "price_asc" && sortVal != "price_desc" {
		sortVal = ""
	}

	return db.ProductFilter{
		Search:     strings.TrimSpace(q.Get("q")),
		CategoryID: catID,
		Sort:       sortVal,
	}
}

func (a *App) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	base, _ := a.baseView(w, r, "Чудо Обувь - Вход в систему", "Авторизация", "/")
	a.render(w, "login.html", base)
}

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

func (a *App) handleGuest(w http.ResponseWriter, r *http.Request) {
	_, sess := a.getOrCreateSession(w, r)

	a.mu.Lock()
	sess.User = nil
	sess.Draft = nil
	a.mu.Unlock()

	a.setFlash(sess, "info", "Информация", "Открыт гостевой режим просмотра каталога. Поиск, фильтрация и заказ доступны после входа по логину.")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	_, sess := a.getOrCreateSession(w, r)

	a.mu.Lock()
	sess.User = nil
	sess.Draft = nil
	a.mu.Unlock()

	a.setFlash(sess, "info", "Информация", "Сеанс завершен. Вы вышли из учетной записи.")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *App) handleProductDetail(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "Чудо Обувь - Карточка товара", "Карточка товара", "/")
	if base.User == nil {
		a.setFlash(sess, "info", "Информация", "Для просмотра карточки товара и оформления заказа войдите в систему по логину.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	productID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || productID <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Некорректный идентификатор товара.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	detail, err := a.store.GetProductDetail(r.Context(), productID, time.Now())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.setFlash(sess, "error", "Ошибка", "Выбранный товар не найден в базе данных.")
		} else {
			a.setFlash(sess, "error", "Ошибка", "Не удалось загрузить карточку товара из базы данных.")
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	detail.ImageURL = a.resolveImageURL(detail.ImageURL)

	view := ProductView{
		BaseView: base,
		Product:  detail,
	}
	a.render(w, "product.html", view)
}

func (a *App) handleCartAdd(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/")
	if base.User == nil {
		a.setFlash(sess, "error", "Ошибка", "Неавторизованный пользователь не может оформлять заказ. Войдите по логину.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	err := r.ParseForm()
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Некорректные данные формы добавления товара.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	productID, err := strconv.Atoi(r.FormValue("product_id"))
	if err != nil || productID <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Не указан товар для добавления в заказ.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	backToProduct := "/products/" + strconv.Itoa(productID)

	sizeID, err := strconv.Atoi(r.FormValue("size_id"))
	if err != nil || sizeID <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Выберите доступный размер обуви из списка.")
		http.Redirect(w, r, backToProduct, http.StatusSeeOther)
		return
	}

	qty, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil || qty <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Количество пар должно быть целым положительным числом.")
		http.Redirect(w, r, backToProduct, http.StatusSeeOther)
		return
	}

	detail, err := a.store.GetProductDetail(r.Context(), productID, time.Now())
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Товар не найден при проверке актуальных остатков.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	var matchedSize *models.SizeStock
	for i := range detail.AvailableSizes {
		if detail.AvailableSizes[i].SizeID == sizeID {
			matchedSize = &detail.AvailableSizes[i]
			break
		}
	}
	if matchedSize == nil {
		a.setFlash(sess, "error", "Ошибка", "Выбранный размер недоступен для заказа или закончился на складе.")
		http.Redirect(w, r, backToProduct, http.StatusSeeOther)
		return
	}

	a.mu.Lock()
	existingIndex := -1
	existingQty := 0
	for i, item := range sess.Draft {
		if item.ProductID == productID && item.SizeID == sizeID {
			existingIndex = i
			existingQty = item.Quantity
			break
		}
	}
	if existingQty+qty > matchedSize.Quantity {
		a.mu.Unlock()
		a.setFlash(
			sess,
			"error",
			"Ошибка",
			"Превышен доступный остаток по размеру "+matchedSize.SizeValue+". На складе: "+strconv.Itoa(matchedSize.Quantity)+", в заказе уже: "+strconv.Itoa(existingQty)+".",
		)
		http.Redirect(w, r, backToProduct, http.StatusSeeOther)
		return
	}

	if existingIndex >= 0 {
		sess.Draft[existingIndex].Quantity = existingQty + qty
		sess.Draft[existingIndex].MaxStock = matchedSize.Quantity
		sess.Draft[existingIndex].UnitPrice = detail.FinalPrice
	} else {
		sess.Draft = append(sess.Draft, models.DraftItem{
			ProductID:    detail.ID,
			ProductName:  detail.Name,
			Manufacturer: detail.Manufacturer,
			SizeID:       matchedSize.SizeID,
			SizeValue:    matchedSize.SizeValue,
			Quantity:     qty,
			MaxStock:     matchedSize.Quantity,
			UnitPrice:    detail.FinalPrice,
		})
	}
	a.mu.Unlock()

	if r.FormValue("go_cart") == "1" {
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	a.setFlash(sess, "info", "Информация", "Позиция добавлена в текущий заказ. Можно выбрать еще товары или перейти к подтверждению.")
	http.Redirect(w, r, backToProduct, http.StatusSeeOther)
}

func (a *App) handleCartPage(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "Чудо Обувь - Оформление заказа", "Оформление заказа", "/")
	if base.User == nil {
		a.setFlash(sess, "info", "Информация", "Для оформления заказа выполните вход по логину.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	a.mu.Lock()
	items := make([]models.DraftItem, len(sess.Draft))
	copy(items, sess.Draft)
	a.mu.Unlock()

	total := 0.0
	for _, it := range items {
		total += float64(it.Quantity) * it.UnitPrice
	}

	var clients []models.User
	if base.User.IsStaff() {
		var err error
		clients, err = a.store.ListUsers(r.Context())
		if err != nil {
			http.Error(w, "ошибка загрузки списка клиентов", http.StatusInternalServerError)
			return
		}
	}

	view := CartView{
		BaseView:        base,
		Items:           items,
		TotalSum:        total,
		Clients:         clients,
		SelectedClient:  base.User.ID,
		DefaultDateISO:  time.Now().Format("2006-01-02"),
		CanSelectClient: base.User.IsStaff(),
	}
	a.render(w, "cart.html", view)
}

func (a *App) handleCartUpdate(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/cart")
	if base.User == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	productID, err := strconv.Atoi(r.FormValue("product_id"))
	if err != nil {
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}
	sizeID, err := strconv.Atoi(r.FormValue("size_id"))
	if err != nil {
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}
	qty, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil || qty < 0 {
		a.setFlash(sess, "error", "Ошибка", "Введите корректное целое количество (от 1 и выше).")
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	if qty == 0 {
		a.removeDraftItem(sess, productID, sizeID)
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	detail, err := a.store.GetProductDetail(r.Context(), productID, time.Now())
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Не удалось проверить остаток товара на складе.")
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	maxQty := 0
	for _, sz := range detail.AvailableSizes {
		if sz.SizeID == sizeID {
			maxQty = sz.Quantity
			break
		}
	}
	if qty > maxQty {
		a.setFlash(sess, "error", "Ошибка", "Нельзя указать количество больше доступного остатка ("+strconv.Itoa(maxQty)+").")
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	a.mu.Lock()
	for i := range sess.Draft {
		if sess.Draft[i].ProductID == productID && sess.Draft[i].SizeID == sizeID {
			sess.Draft[i].Quantity = qty
			sess.Draft[i].MaxStock = maxQty
			sess.Draft[i].UnitPrice = detail.FinalPrice
			break
		}
	}
	a.mu.Unlock()

	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func (a *App) handleCartRemove(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/cart")
	if base.User == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()
	productID, _ := strconv.Atoi(r.FormValue("product_id"))
	sizeID, _ := strconv.Atoi(r.FormValue("size_id"))
	a.removeDraftItem(sess, productID, sizeID)

	a.setFlash(sess, "info", "Информация", "Позиция убрана из черновика заказа.")
	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func (a *App) removeDraftItem(sess *sessionData, productID int, sizeID int) {
	a.mu.Lock()
	defer a.mu.Unlock()

	filtered := sess.Draft[:0]
	for _, it := range sess.Draft {
		if it.ProductID == productID && it.SizeID == sizeID {
			continue
		}
		filtered = append(filtered, it)
	}
	sess.Draft = filtered
}

func (a *App) handleCartCancel(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/")
	if base.User == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	a.mu.Lock()
	sess.Draft = nil
	a.mu.Unlock()

	a.setFlash(sess, "info", "Информация", "Оформление заказа отменено. Остатки в базе данных не изменены.")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) handleCartConfirm(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/cart")
	if base.User == nil {
		a.setFlash(sess, "error", "Ошибка", "Для подтверждения заказа требуется авторизация.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()
	targetUserID := base.User.ID
	if base.User.IsStaff() {
		parsedClientID, err := strconv.Atoi(r.FormValue("client_id"))
		if err == nil && parsedClientID > 0 {
			targetUserID = parsedClientID
		}
	}

	orderDate := time.Now()
	if base.User.IsStaff() && r.FormValue("order_date") != "" {
		parsedDate, err := time.Parse("2006-01-02", r.FormValue("order_date"))
		if err != nil {
			a.setFlash(sess, "error", "Ошибка", "Укажите корректную дату заказа в формате ГГГГ-ММ-ДД.")
			http.Redirect(w, r, "/cart", http.StatusSeeOther)
			return
		}
		orderDate = parsedDate
	}

	a.mu.Lock()
	items := make([]models.DraftItem, len(sess.Draft))
	copy(items, sess.Draft)
	a.mu.Unlock()

	if len(items) == 0 {
		a.setFlash(sess, "warning", "Предупреждение", "В заказе нет ни одной позиции. Добавьте товары из каталога перед подтверждением.")
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	orderID, err := a.store.CreateOrder(r.Context(), targetUserID, orderDate, items, time.Now())
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Не удалось оформить заказ: "+err.Error())
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}

	a.mu.Lock()
	sess.Draft = nil
	a.mu.Unlock()

	a.setFlash(sess, "info", "Информация", "Заказ №"+strconv.Itoa(orderID)+" оформлен. Остатки в каталоге обновлены.")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) handleOrdersList(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "Чудо Обувь - Список заказов", "Список заказов", "/")
	if base.User == nil {
		a.setFlash(sess, "info", "Информация", "Войдите под учетной записью Менеджера или Администратора.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if !base.User.IsStaff() {
		http.Error(w, "Доступ запрещен: список заказов доступен только Менеджеру и Администратору", http.StatusForbidden)
		return
	}

	orders, err := a.store.ListOrders(r.Context())
	if err != nil {
		http.Error(w, "ошибка загрузки списка заказов", http.StatusInternalServerError)
		return
	}

	view := OrdersView{
		BaseView: base,
		Orders:   orders,
	}
	a.render(w, "orders.html", view)
}

func (a *App) handleOrderDetail(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "Чудо Обувь - Состав заказа", "Состав заказа", "/orders")
	if base.User == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if !base.User.IsStaff() {
		http.Error(w, "Доступ запрещен", http.StatusForbidden)
		return
	}

	orderID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || orderID <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Некорректный номер заказа.")
		http.Redirect(w, r, "/orders", http.StatusSeeOther)
		return
	}

	detail, err := a.store.GetOrderDetail(r.Context(), orderID)
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Заказ не найден.")
		http.Redirect(w, r, "/orders", http.StatusSeeOther)
		return
	}

	view := OrderDetailView{
		BaseView: base,
		Order:    detail,
		CanEdit:  base.User.IsAdmin(),
	}
	a.render(w, "order_detail.html", view)
}

func (a *App) handleOrderDelete(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/orders")
	if base.User == nil || !base.User.IsStaff() {
		http.Error(w, "Доступ запрещен", http.StatusForbidden)
		return
	}

	orderID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || orderID <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Некорректный номер заказа для удаления.")
		http.Redirect(w, r, "/orders", http.StatusSeeOther)
		return
	}

	err = a.store.DeleteOrder(r.Context(), orderID)
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Не удалось удалить заказ: "+err.Error())
		http.Redirect(w, r, "/orders", http.StatusSeeOther)
		return
	}

	a.setFlash(sess, "info", "Информация", "Заказ №"+strconv.Itoa(orderID)+" удален, товары возвращены на склад.")
	http.Redirect(w, r, "/orders", http.StatusSeeOther)
}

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

func (a *App) handleOrderItemDelete(w http.ResponseWriter, r *http.Request) {
	base, sess := a.baseView(w, r, "", "", "/orders")
	if base.User == nil || !base.User.IsAdmin() {
		http.Error(w, "Доступ запрещен: удаление позиций из заказа разрешено только Администратору", http.StatusForbidden)
		return
	}

	orderID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || orderID <= 0 {
		http.Redirect(w, r, "/orders", http.StatusSeeOther)
		return
	}
	backURL := "/orders/" + strconv.Itoa(orderID)

	itemID, err := strconv.Atoi(r.PathValue("itemId"))
	if err != nil || itemID <= 0 {
		a.setFlash(sess, "error", "Ошибка", "Некорректная позиция заказа.")
		http.Redirect(w, r, backURL, http.StatusSeeOther)
		return
	}

	err = a.store.DeleteOrderItem(r.Context(), orderID, itemID)
	if err != nil {
		a.setFlash(sess, "error", "Ошибка", "Не удалось удалить позицию из заказа.")
		http.Redirect(w, r, backURL, http.StatusSeeOther)
		return
	}

	a.setFlash(sess, "info", "Информация", "Позиция удалена из заказа, остатки на складе пересчитаны.")
	http.Redirect(w, r, backURL, http.StatusSeeOther)
}
