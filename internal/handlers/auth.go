package handlers

import (
	"kitty-store/internal/database"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) getStore() *sessions.CookieStore {
	return sessions.NewCookieStore([]byte(h.sessionSecret))
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	if _, ok := session.Values["user_id"].(int); ok {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	h.RenderPage(w, r, "login", nil)
}

func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	h.RenderPage(w, r, "register", nil)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")
	username := r.FormValue("username")

	if email == "" || password == "" {
		http.Error(w, "Email и пароль обязательны", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Ошибка хэширования", http.StatusInternalServerError)
		return
	}

	var userID int
	err = database.DB.QueryRow(
		"INSERT INTO users (email, username, password_hash, balance_rub) VALUES ($1, $2, $3, 0) RETURNING id",
		email, username, string(hash),
	).Scan(&userID)

	if err != nil {
		log.Println("Ошибка регистрации:", err)
		http.Error(w, "Пользователь с таким email уже существует", http.StatusConflict)
		return
	}

	session, _ := h.getStore().Get(r, "kitty-session")
	session.Options = &sessions.Options{Path: "/", MaxAge: 86400 * 7, HttpOnly: true}
	session.Values["user_id"] = userID
	if err := session.Save(r, w); err != nil {
		log.Println("Ошибка сохранения сессии:", err)
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	var id int
	var hash string
	err := database.DB.QueryRow("SELECT id, password_hash FROM users WHERE email = $1", email).Scan(&id, &hash)
	if err != nil {
		log.Println("Пользователь не найден:", email)
		http.Error(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		log.Println("Неверный пароль для:", email)
		http.Error(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	session, _ := h.getStore().Get(r, "kitty-session")
	session.Options = &sessions.Options{Path: "/", MaxAge: 86400 * 7, HttpOnly: true}
	session.Values["user_id"] = id
	if err := session.Save(r, w); err != nil {
		log.Println("Ошибка сохранения сессии при входе:", err)
	}

	log.Printf("✅ Успешный вход: %s (ID: %d)", email, id)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) LogoutConfirm(w http.ResponseWriter, r *http.Request) {
	h.RenderPage(w, r, "logout_confirm", nil)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	session.Options = &sessions.Options{Path: "/", MaxAge: -1}
	session.Save(r, w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
