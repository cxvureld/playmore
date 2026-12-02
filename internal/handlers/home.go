package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"kitty-store/internal/kosell"
)

type Handler struct {
	kosellClient  *kosell.Client
	tmpl          *template.Template
	sessionSecret string
}

func NewHandler(k *kosell.Client, t *template.Template, secret string) *Handler {
	return &Handler{
		kosellClient:  k,
		tmpl:          t,
		sessionSecret: secret,
	}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	if _, ok := session.Values["user_id"].(int); ok {
		http.Redirect(w, r, "/catalog", http.StatusSeeOther)
		return
	}
	h.RenderPage(w, r, "landing", nil)
}

func (h *Handler) Catalog(w http.ResponseWriter, r *http.Request) {
	products, _ := h.kosellClient.GetProducts()

	query := strings.ToLower(r.URL.Query().Get("q"))
	pageStr := r.URL.Query().Get("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	var filtered []kosell.Product
	for _, p := range products {
		if query == "" || strings.Contains(strings.ToLower(p.Name), query) {
			filtered = append(filtered, p)
		}
	}

	limit := 15
	start := (page - 1) * limit
	end := start + limit

	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	pagedProducts := filtered[start:end]
	hasMore := end < len(filtered)

	data := map[string]interface{}{
		"Products": pagedProducts,
		"Query":    query,
		"Page":     page,
		"HasMore":  hasMore,
		"Total":    len(filtered),
	}

	if r.Header.Get("HX-Request") == "true" {
		h.tmpl.ExecuteTemplate(w, "game_cards", data)
		h.tmpl.ExecuteTemplate(w, "load_more_btn", data)
		return
	}

	h.RenderPage(w, r, "catalog", data)
}

func (h *Handler) OfflinePage(w http.ResponseWriter, r *http.Request) {
	h.RenderPage(w, r, "offline", nil)
}
