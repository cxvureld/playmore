package kosell

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Структура игры (точно по JSON от KOSell)
type Product struct {
	ID                int     `json:"id"`
	Name              string  `json:"name"`
	ImageURL          string  `json:"header_image"`
	PricePerHourUSD   float64 `json:"price_per_hour_usd"`
	PricePerHourRub   float64 `json:"price_per_hour_rub"`
	AvailableAccounts int     `json:"available_accounts"`
	MinHours          int     `json:"min_hours"`
	MaxHours          int     `json:"max_hours"`
	USDRubRate        float64 `json:"usd_rub_rate"`
}

func (c *Client) GetProducts() ([]Product, error) {
	url := fmt.Sprintf("%s/rental/products", c.baseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var products []Product
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, err
	}

	return products, nil
}

// Структура ответа при аренде
type RentResponse struct {
	Success   bool   `json:"success"`
	RentalUID string `json:"rental_uid"`
	Delivery  string `json:"delivery"`
	Message   string `json:"message"`
}

// Реальный вызов аренды
func (c *Client) RentAccount(productID int, hours int, idempotencyKey string) (*RentResponse, error) {
	url := fmt.Sprintf("%s/rental/rent", c.baseURL)

	payload := map[string]interface{}{
		"product_id":          productID,
		"duration_hours":      hours,
		"currency":            "RUB",
		"verify_before_issue": true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idempotencyKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	var rentResp RentResponse
	if err := json.NewDecoder(resp.Body).Decode(&rentResp); err != nil {
		return nil, err
	}

	return &rentResp, nil
}
