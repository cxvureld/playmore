package handlers

import (
	"net/http"
)

func (h *Handler) SwitchCurrency(w http.ResponseWriter, r *http.Request) {
	currency := r.URL.Query().Get("c")
	if currency != "RUB" && currency != "USD" {
		currency = "USD"
	}

	session, _ := h.getStore().Get(r, "kitty-session")
	session.Values["currency"] = currency
	session.Save(r, w)

	// Возвращаем пользователя на ту же страницу
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}
