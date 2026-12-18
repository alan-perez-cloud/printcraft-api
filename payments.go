package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

// CreateCheckout crea el link de pago con el proveedor activo.
// Si POLAR_ACCESS_TOKEN está en el .env se usa Polar; si no, Lemon Squeezy.
func CreateCheckout(orderID int, product string, amount float64, guestToken string) (string, error) {
	if os.Getenv("POLAR_ACCESS_TOKEN") != "" {
		return createPolarCheckout(orderID)
	}
	return createLemonCheckout(orderID, product)
}

// paidOrder: datos del pago que llegan en el webhook, sea del proveedor que sea.
type paidOrder struct {
	Email      string
	TestMode   bool
	ReceiptURL string
	Total      int // en céntimos
	Currency   string
}

// markOrderPaid marca la orden como pagada, crea el pdf_job, avisa por email y encola el PDF.
// Si la orden ya estaba pagada (reintento del webhook) no hace nada.
func markOrderPaid(orderID int, p paidOrder) error {
	ctx := context.Background()
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var designID int
	var fulfillmentType string
	err = tx.QueryRow(ctx,
		`UPDATE orders
		 SET status='paid', customer_email=$2, test_mode=$3, receipt_url=$4, ls_total=$5, ls_currency=$6
		 WHERE id=$1 AND status <> 'paid' RETURNING design_id, fulfillment_type`,
		orderID, p.Email, p.TestMode, p.ReceiptURL, p.Total, p.Currency,
	).Scan(&designID, &fulfillmentType)
	if errors.Is(err, pgx.ErrNoRows) {
		fmt.Printf("Webhook repetido u orden inexistente (order %d): no se hace nada\n", orderID)
		return nil
	}
	if err != nil {
		return err
	}

	var config json.RawMessage
	tx.QueryRow(ctx, "SELECT config FROM designs WHERE id=$1", designID).Scan(&config)

	if _, err = tx.Exec(ctx,
		"INSERT INTO pdf_jobs (order_id, status, config) VALUES ($1, 'pending', $2)",
		orderID, config,
	); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	var emailCfg struct {
		PrimaryAlphabet   string  `json:"primary_alphabet"`
		SecondaryAlphabet *string `json:"secondary_alphabet"`
		KeycapMode        string  `json:"keycap_mode"`
	}
	json.Unmarshal(config, &emailCfg)
	secondary := ""
	if emailCfg.SecondaryAlphabet != nil {
		secondary = *emailCfg.SecondaryAlphabet
	}

	emailData := OrderEmailData{
		CustomerEmail:     p.Email,
		OrderID:           orderID,
		FulfillmentType:   fulfillmentType,
		PrimaryAlphabet:   emailCfg.PrimaryAlphabet,
		SecondaryAlphabet: secondary,
		KeycapMode:        emailCfg.KeycapMode,
	}
	if fulfillmentType == "print" {
		if err := sendCustomerEmail(emailData); err != nil {
			fmt.Printf("Error enviando email cliente (order %d): %v\n", orderID, err)
		}
	}
	if err := sendAdminNotification(emailData, p.Total, p.Currency); err != nil {
		fmt.Printf("Error enviando email admin (order %d): %v\n", orderID, err)
	}

	rdb.LPush(ctx, "pdf_jobs_queue", orderID)
	return nil
}
