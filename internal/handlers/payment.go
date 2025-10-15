package handlers

import (
	"encoding/json"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"log"
	"net/http"
)

type YooKassaHandler struct {
	ShopID    string
	SecretKey string
}

type PaymentRequest struct {
	Amount       string `json:"amount"`
	Currency     string `json:"currency"`
	Description  string `json:"description"`
	ReturnURL    string `json:"return_url"`
	PaymentToken string `json:"payment_token"`
	PaymentType  string `json:"payment_method_data"`
}

func NewYooKassaHandler(shopID, secretKey string) *YooKassaHandler {
	return &YooKassaHandler{
		ShopID:    shopID,
		SecretKey: secretKey,
	}
}

func (h *YooKassaHandler) CreateTestPayment(c echo.Context) error {
	var req PaymentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
	}

	client := resty.New()
	idempotenceKey := uuid.New().String()

	paymentData := map[string]interface{}{
		"payment_token": req.PaymentToken,
		"amount": map[string]interface{}{
			"value":    req.Amount,
			"currency": "RUB",
		},
		"capture": true,
		"payment_method_data": map[string]interface{}{
			"type": req.PaymentType,
		},
		"confirmation": map[string]interface{}{
			"type":       "redirect",
			"return_url": req.ReturnURL,
		},
		"description": req.Description,
	}

	resp, err := client.R().
		SetBasicAuth(h.ShopID, h.SecretKey).
		SetHeader("Content-Type", "application/json").
		SetHeader("Idempotence-Key", idempotenceKey).
		SetBody(paymentData).
		Post("https://api.yookassa.ru/v3/payments")

	if err != nil {
		log.Println("Error creating payment:", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "invalid response from YooKassa"})
	}

	return c.JSON(http.StatusOK, result)
}

func (h *YooKassaHandler) Notification(c echo.Context) error {
	var body map[string]interface{}
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
	}

	log.Printf("📦 Notification received: %+v\n", body)

	return c.JSON(http.StatusOK, map[string]string{"status": "OK"})
}
