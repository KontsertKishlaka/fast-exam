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
