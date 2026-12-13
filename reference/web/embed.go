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
