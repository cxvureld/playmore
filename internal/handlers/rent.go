package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"kitty-store/internal/database"
	"kitty-store/internal/kosell"

	"github.com/google/uuid"
)

type RentRequest struct {
	ProductID int `json:"product_id"`
	Hours     int `json:"hours"`
}

func (h *Handler) CreateRent(w http.ResponseWriter, r *http.Request) {
	session, _ := h.getStore().Get(r, "kitty-session")
	userID, ok := session.Values["user_id"].(int)
	if !ok || userID == 0 {
		http.Error(w, "Неавторизован", http.StatusUnauthorized)
		return
	}

	var req RentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	// 1. Получаем актуальную цену
	products, err := h.kosellClient.GetProducts()
	if err != nil {
		http.Error(w, "Ошибка получения каталога", http.StatusInternalServerError)
		return
	}

	var game kosell.Product
	found := false
	for _, p := range products {
		if p.ID == req.ProductID {
			game = p
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "Игра не найдена", http.StatusNotFound)
		return
	}

	// 2. Считаем цену (наценка x3 + в копейки)
	totalPriceKopecks := int64(game.PricePerHourRub*3.0*100) * int64(req.Hours)

	// 3. Транзакция: списание
	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var balanceKopecks int64
	err = tx.QueryRow("SELECT balance_rub FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&balanceKopecks)
	if err != nil {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	if balanceKopecks < totalPriceKopecks {
		http.Error(w, "Недостаточно средств", http.StatusPaymentRequired)
		return
	}

	_, err = tx.Exec("UPDATE users SET balance_rub = balance_rub - $1 WHERE id = $2", totalPriceKopecks, userID)
	if err != nil {
		http.Error(w, "Ошибка списания", http.StatusInternalServerError)
		return
	}

	// Создаем заказ
	var orderID int64
	err = tx.QueryRow(`INSERT INTO orders (user_id, product_id, product_name, hours, total_price_rub, status) 
		VALUES ($1, $2, $3, $4, $5, 'pending') RETURNING id`,
		userID, game.ID, game.Name, req.Hours, totalPriceKopecks).Scan(&orderID)

	if err != nil {
		http.Error(w, "Ошибка создания заказа", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
		return
	}

	// 4. Вызов KOSell API
	idempotencyKey := uuid.New().String()

	rentResp, err := h.kosellClient.RentAccount(game.ID, req.Hours, idempotencyKey)
	if err != nil {
		log.Printf("❌ Ошибка API KOSell: %v", err)
		// TODO: Возврат средств
		http.Error(w, "Ошибка поставщика услуг", http.StatusInternalServerError)
		return
	}

	// Сохраняем rental_uid
	database.DB.Exec("UPDATE orders SET rental_uid = $1, status = 'active' WHERE id = $2", rentResp.RentalUID, orderID)

	// Если нужно ждать доставку — запускаем горутину
	if rentResp.Delivery == "queued" {
		go h.pollDeliveryStatus(rentResp.RentalUID, orderID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Аренда создана"})
}

func (h *Handler) pollDeliveryStatus(rentalUID string, orderID int64) {
	for i := 0; i < 10; i++ {
		time.Sleep(3 * time.Second)
		log.Printf("Опрос статуса для %s (попытка %d)", rentalUID, i+1)
		// В будущем: GET /rental/delivery/{rental_uid}
	}
}
