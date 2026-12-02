package handlers

import (
	"fmt"
	"kitty-store/internal/database"
	"net/http"
)

func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, _ := h.getStore().Get(r, "kitty-session")
		userID, ok := session.Values["user_id"].(int)
		if !ok || userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	userID := session.Values["user_id"].(int)

	var balanceKopecks int64
	var email string
	err := database.DB.QueryRow("SELECT email, balance_rub FROM users WHERE id = $1", userID).Scan(&email, &balanceKopecks)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	balanceRub := float64(balanceKopecks) / 100.0

	rows, _ := database.DB.Query(`
		SELECT id, product_name, hours, total_price_rub, status, created_at 
		FROM orders WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	defer rows.Close()

	type Order struct {
		ID        int
		Name      string
		Hours     int
		Price     float64
		Status    string
		CreatedAt string
	}

	var orders []Order
	for rows.Next() {
		var o Order
		var priceKopecks int64
		rows.Scan(&o.ID, &o.Name, &o.Hours, &priceKopecks, &o.Status, &o.CreatedAt)
		o.Price = float64(priceKopecks) / 100.0
		orders = append(orders, o)
	}

	h.RenderPage(w, r, "dashboard", map[string]interface{}{
		"ActivePage": "dashboard",
		"Email":      email,
		"Balance":    balanceRub,
		"Orders":     orders,
	})
}

func (h *Handler) TopupPage(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	userID := session.Values["user_id"].(int)

	var balanceKopecks int64
	database.DB.QueryRow("SELECT balance_rub FROM users WHERE id = $1", userID).Scan(&balanceKopecks)
	balanceRub := float64(balanceKopecks) / 100.0

	h.RenderPage(w, r, "topup", map[string]interface{}{
		"Balance": balanceRub,
	})
}

func (h *Handler) TopupSubmit(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	userID := session.Values["user_id"].(int)

	amountStr := r.FormValue("amount")
	var amountRub float64
	fmt.Sscanf(amountStr, "%f", &amountRub)
	amountKopecks := int64(amountRub * 100)

	if amountKopecks <= 0 {
		http.Error(w, "Неверная сумма", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec("INSERT INTO topup_requests (user_id, amount_rub) VALUES ($1, $2)", userID, amountKopecks)
	if err != nil {
		http.Error(w, "Ошибка создания заявки", http.StatusInternalServerError)
		return
	}

	h.RenderPage(w, r, "topup_success", nil)
}
