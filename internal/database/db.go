package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

func InitDB() {
	var err error
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("❌ DATABASE_URL не задан в .env")
	}

	DB, err = sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("База данных недоступна:", err)
	}

	// Таблица пользователей
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		username VARCHAR(50),
		password_hash TEXT,
		balance_rub BIGINT DEFAULT 0,
		is_admin BOOLEAN DEFAULT FALSE,
		is_banned BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`

	// Таблица заказов
	createOrdersTable := `
	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		user_id INTEGER REFERENCES users(id),
		product_id INTEGER NOT NULL,
		product_name TEXT NOT NULL,
		hours INTEGER NOT NULL,
		total_price_rub BIGINT NOT NULL,
		status VARCHAR(50) DEFAULT 'pending',
		rental_uid VARCHAR(255),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`

	// Таблица заявок на пополнение
	createTopupTable := `
	CREATE TABLE IF NOT EXISTS topup_requests (
		id SERIAL PRIMARY KEY,
		user_id INTEGER REFERENCES users(id),
		amount_rub BIGINT NOT NULL,
		status VARCHAR(50) DEFAULT 'pending',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = DB.Exec(createUsersTable)
	if err != nil {
		log.Fatal("Ошибка создания users:", err)
	}
	_, err = DB.Exec(createOrdersTable)
	if err != nil {
		log.Fatal("Ошибка создания orders:", err)
	}
	_, err = DB.Exec(createTopupTable)
	if err != nil {
		log.Fatal("Ошибка создания topup_requests:", err)
	}

	// Создаем тестовых пользователей
	createTestUsers()

	log.Println("✅ База данных PostgreSQL инициализирована")
}

func createTestUsers() {
	testUsers := []struct {
		Email    string
		Password string
		Username string
	}{
		{"user1@playmore.ru", "pass123", "UserOne"},
		{"user2@playmore.ru", "pass123", "UserTwo"},
		{"user3@playmore.ru", "pass123", "UserThree"},
		{"user4@playmore.ru", "pass123", "UserFour"},
	}

	for _, u := range testUsers {
		var exists bool
		DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", u.Email).Scan(&exists)

		if !exists {
			hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)

			_, err := DB.Exec(
				"INSERT INTO users (email, username, password_hash, balance_rub) VALUES ($1, $2, $3, 0)",
				u.Email, u.Username, string(hash),
			)
			if err != nil {
				log.Printf("Ошибка создания пользователя %s: %v", u.Email, err)
			} else {
				log.Printf("👤 Создан тестовый пользователь: %s / %s", u.Email, u.Password)
			}
		}
	}
}
