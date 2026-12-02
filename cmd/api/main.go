package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"kitty-store/internal/database"
	"kitty-store/internal/handlers"
	"kitty-store/internal/kosell"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Файл .env не найден")
	}

	apiKey := os.Getenv("KOSELL_API_KEY")
	baseURL := os.Getenv("KOSELL_BASE_URL")
	sessionSecret := os.Getenv("SESSION_SECRET")

	if apiKey == "" || sessionSecret == "" {
		log.Fatal("❌ KOSELL_API_KEY или SESSION_SECRET не заданы")
	}

	database.InitDB()

	funcMap := template.FuncMap{
		"multiply": func(a, b float64) float64 { return a * b },
		"add":      func(a, b int) int { return a + b },
	}

	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob("web/templates/*.html"))

	kosellClient := kosell.NewClient(baseURL, apiKey)
	h := handlers.NewHandler(kosellClient, tmpl, sessionSecret)

	r := chi.NewRouter()

	// Публичные страницы
	r.Get("/", h.Home)
	r.Get("/catalog", h.Catalog)
	r.Get("/offline", h.OfflinePage)

	// Аутентификация
	r.Get("/login", h.LoginPage)
	r.Get("/register", h.RegisterPage)
	r.Post("/login", h.Login)
	r.Post("/register", h.Register)

	// Выход
	r.Get("/logout", h.Logout)
	r.Get("/logout/confirm", h.LogoutConfirm)

	// API аренды
	r.Post("/api/rent", h.CreateRent)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Личный кабинет и пополнение
	r.Get("/dashboard", h.AuthMiddleware(h.Dashboard))
	r.Get("/topup", h.AuthMiddleware(h.TopupPage))
	r.Post("/topup/submit", h.AuthMiddleware(h.TopupSubmit))

	log.Println("🚀 Playmore сервер запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
