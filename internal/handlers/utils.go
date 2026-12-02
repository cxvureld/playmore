package handlers

import (
	"bytes"
	"html/template"
	"kitty-store/internal/database"
	"net/http"
)

func (h *Handler) RenderPage(w http.ResponseWriter, r *http.Request, tmplName string, data map[string]interface{}) {
	var buf bytes.Buffer

	if err := h.tmpl.ExecuteTemplate(&buf, tmplName, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if data == nil {
		data = make(map[string]interface{})
	}
	data["Content"] = template.HTML(buf.String())
	data["ActivePage"] = tmplName

	session, _ := h.getStore().Get(r, "kitty-session")

	userID, ok := session.Values["user_id"].(int)
	if ok && userID > 0 {
		data["IsLoggedIn"] = true
		var email string
		var balanceKopecks int64
		// Получаем email и баланс (в копейках)
		database.DB.QueryRow("SELECT email, balance_rub FROM users WHERE id = $1", userID).Scan(&email, &balanceKopecks)
		data["UserEmail"] = email
		data["Balance"] = float64(balanceKopecks) / 100.0 // Переводим в рубли
	} else {
		data["IsLoggedIn"] = false
		data["Balance"] = 0.0
	}

	currency := "USD"
	if val, ok := session.Values["currency"].(string); ok {
		currency = val
	} else {
		country := r.Header.Get("CF-IPCountry")
		if country == "" {
			country = "RU"
		}
		if country == "RU" {
			currency = "RUB"
		}
	}
	data["Currency"] = currency

	if err := h.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
