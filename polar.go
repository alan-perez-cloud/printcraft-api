package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Polar (merchant of record). Variables del .env:
//   POLAR_ACCESS_TOKEN    token de la organización (scope checkouts:write)
//   POLAR_PRODUCT_PDF     ID del producto digital
//   POLAR_WEBHOOK_SECRET  secreto del webhook (whsec_...)
//   POLAR_API_URL         opcional; https://sandbox-api.polar.sh para pruebas
//   POLAR_SUCCESS_URL     opcional; a dónde vuelve el cliente después de pagar

func polarAPIURL() string {
	if u := os.Getenv("POLAR_API_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://api.polar.sh"
}

func createPolarCheckout(orderID int) (string, error) {
	payload := map[string]any{
		"products": []string{os.Getenv("POLAR_PRODUCT_PDF")},
		"metadata": map[string]string{"order_id": strconv.Itoa(orderID)},
	}
	if u := os.Getenv("POLAR_SUCCESS_URL"); u != "" {
		payload["success_url"] = u
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", polarAPIURL()+"/v1/checkouts/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+os.Getenv("POLAR_ACCESS_TOKEN"))

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return "", fmt.Errorf("polar respondió %d: %s", resp.StatusCode, msg)
	}
	var result struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.URL, nil
}

// verifyPolarSignature: Standard Webhooks. Firma = base64(HMAC-SHA256("id.timestamp.body")).
// Acepta las dos formas de clave que usa Polar: el secreto decodificado (estándar)
// y los bytes del texto completo "whsec_..." (secretos antiguos).
func verifyPolarSignature(secret, id, timestamp, signatureHeader string, body []byte) bool {
	if secret == "" || id == "" || timestamp == "" || signatureHeader == "" {
		return false
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	if d := time.Since(time.Unix(ts, 0)); d > 5*time.Minute || d < -5*time.Minute {
		return false
	}
	keys := [][]byte{[]byte(secret)}
	if dec, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_")); err == nil {
		keys = append(keys, dec)
	}
	signed := id + "." + timestamp + "." + string(body)
	for _, key := range keys {
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(signed))
		expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
		for _, part := range strings.Fields(signatureHeader) {
			sig := strings.TrimPrefix(part, "v1,")
			if hmac.Equal([]byte(sig), []byte(expected)) {
				return true
			}
		}
	}
	return false
}

func polarWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "cuerpo inválido", http.StatusBadRequest)
		return
	}
	if !verifyPolarSignature(os.Getenv("POLAR_WEBHOOK_SECRET"),
		r.Header.Get("webhook-id"), r.Header.Get("webhook-timestamp"), r.Header.Get("webhook-signature"), body) {
		http.Error(w, "firma inválida", http.StatusUnauthorized)
		return
	}

	var event struct {
		Type string `json:"type"`
		Data struct {
			ID          string         `json:"id"`
			TotalAmount int            `json:"total_amount"`
			Currency    string         `json:"currency"`
			Metadata    map[string]any `json:"metadata"`
			Customer    struct {
				Email string `json:"email"`
			} `json:"customer"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if event.Type != "order.paid" {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	orderID, err := strconv.Atoi(fmt.Sprint(event.Data.Metadata["order_id"]))
	if err != nil {
		http.Error(w, "order_id inválido", http.StatusBadRequest)
		return
	}
	if err := markOrderPaid(orderID, paidOrder{
		Email:    event.Data.Customer.Email,
		TestMode: strings.Contains(polarAPIURL(), "sandbox"),
		Total:    event.Data.TotalAmount,
		Currency: strings.ToUpper(event.Data.Currency),
	}); err != nil {
		fmt.Printf("Error en webhook de Polar (order %d): %v\n", orderID, err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
