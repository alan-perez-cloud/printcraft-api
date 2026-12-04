package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

type OrderEmailData struct {
	CustomerEmail     string
	PrimaryAlphabet   string
	SecondaryAlphabet string
	KeycapMode        string
	DownloadURL       string
}

var keycapLabels = map[string]string{
	"white": "Blanco",
	"black": "Negro",
	"gray":  "Plomo",
}

func formatAlphabetLabel(name string) string {
	parts := strings.Split(name, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func sendDigitalEmail(data OrderEmailData) error {
	subject := "Tu pedido de LePrintCraft está listo 🎉"
	primaryLabel := formatAlphabetLabel(data.PrimaryAlphabet)
	keycapLabel := keycapLabels[data.KeycapMode]
	if keycapLabel == "" {
		keycapLabel = data.KeycapMode
	}
	var secondaryLine string
	if data.SecondaryAlphabet != "" {
		secondaryLine = fmt.Sprintf("\nAlfabeto secundario: %s", formatAlphabetLabel(data.SecondaryAlphabet))
	}
	body := fmt.Sprintf(
		"Hola,\n\nGracias por tu compra. Aquí está tu diseño:\n\nAlfabeto principal: %s%s\nEstilo de tecla: %s\n\nDescarga tu PDF aquí: %s\n\nLePrintCraft",
		primaryLabel, secondaryLine, keycapLabel, data.DownloadURL,
	)
	return dispatchEmail(data.CustomerEmail, subject, body)
}

func dispatchEmail(to, subject, body string) error {
	if os.Getenv("ENV") != "production" {
		fmt.Printf("(dev) Email a %s\nAsunto: %s\n%s\n---\n", to, subject, body)
		return nil
	}

	ctx := context.Background()
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("cargando config aws: %w", err)
	}
	client := sesv2.NewFromConfig(cfg)

	from := os.Getenv("SES_FROM_EMAIL")
	if from == "" {
		return fmt.Errorf("SES_FROM_EMAIL no está seteado")
	}

	_, err = client.SendEmail(ctx, &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(from),
		Destination: &types.Destination{
			ToAddresses: []string{to},
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{Data: aws.String(subject)},
				Body:    &types.Body{Text: &types.Content{Data: aws.String(body)}},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("enviando email via SES: %w", err)
	}
	return nil
}