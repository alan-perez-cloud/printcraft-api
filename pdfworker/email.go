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
	SecondaryColor    string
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
	hasSecondary := data.SecondaryAlphabet != ""
	teclado := "1 alfabeto"
	if hasSecondary {
		teclado = "2 alfabetos"
	}
	secondaryLabel := ""
	if hasSecondary {
		secondaryLabel = formatAlphabetLabel(data.SecondaryAlphabet)
	}

	// Plain text
	var secondaryLineTxt string
	if hasSecondary {
		secondaryLineTxt = fmt.Sprintf("\nAlfabeto secundario: %s", secondaryLabel)
	}
	textBody := fmt.Sprintf(
		"Hola,\n\nGracias por tu compra. Aquí está tu diseño:\n\nTeclado: %s\nAlfabeto principal: %s%s\nEstilo de tecla: %s\n\nDescarga tu PDF aquí: %s\n\nLePrintCraft",
		teclado, primaryLabel, secondaryLineTxt, keycapLabel, data.DownloadURL,
	)

	// HTML
	var secondaryRowHTML string
	if hasSecondary {
		swatch := fmt.Sprintf(
			`<span style="display:inline-block;width:12px;height:12px;background:%s;border-radius:2px;border:1px solid #ddd;margin-right:6px;vertical-align:middle;"></span>`,
			data.SecondaryColor,
		)
		secondaryRowHTML = fmt.Sprintf(`
        <tr>
          <td style="padding:5px 16px 5px 0;color:#666;font-size:0.82em;text-transform:uppercase;letter-spacing:0.05em;white-space:nowrap;">Alfabeto secundario</td>
          <td style="padding:5px 0;font-weight:600;">%s%s</td>
        </tr>`, swatch, secondaryLabel)
	}
	htmlBody := fmt.Sprintf(`<!DOCTYPE html>
<html lang="es">
<body style="font-family:Arial,sans-serif;color:#2a2a2a;max-width:480px;margin:0 auto;padding:24px;">
  <h2 style="margin-top:0;font-size:1.1em;">Tu pedido de LePrintCraft está listo 🎉</h2>
  <p style="margin:0 0 16px;">Hola,<br><br>Gracias por tu compra. Aquí está tu diseño:</p>
  <table style="border-collapse:collapse;margin:0 0 20px;">
    <tr>
      <td style="padding:5px 16px 5px 0;color:#666;font-size:0.82em;text-transform:uppercase;letter-spacing:0.05em;white-space:nowrap;">Teclado</td>
      <td style="padding:5px 0;font-weight:600;">%s</td>
    </tr>
    <tr>
      <td style="padding:5px 16px 5px 0;color:#666;font-size:0.82em;text-transform:uppercase;letter-spacing:0.05em;white-space:nowrap;">Alfabeto principal</td>
      <td style="padding:5px 0;font-weight:600;">%s</td>
    </tr>%s
    <tr>
      <td style="padding:5px 16px 5px 0;color:#666;font-size:0.82em;text-transform:uppercase;letter-spacing:0.05em;white-space:nowrap;">Estilo de tecla</td>
      <td style="padding:5px 0;font-weight:600;">%s</td>
    </tr>
  </table>
  <p style="margin:0 0 24px;">
    <a href="%s" style="background:#3a7d44;color:#fff;padding:12px 20px;border-radius:8px;text-decoration:none;font-weight:700;font-size:0.9em;">Descargar PDF</a>
  </p>
  <p style="color:#888;font-size:0.8em;margin:0;">LePrintCraft</p>
</body>
</html>`, teclado, primaryLabel, secondaryRowHTML, keycapLabel, data.DownloadURL)

	return dispatchEmail(data.CustomerEmail, subject, textBody, htmlBody)
}

func dispatchEmail(to, subject, textBody, htmlBody string) error {
	if os.Getenv("ENV") != "production" {
		fmt.Printf("(dev) Email a %s\nAsunto: %s\n%s\n---\n", to, subject, textBody)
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
				Body: &types.Body{
					Text: &types.Content{Data: aws.String(textBody)},
					Html: &types.Content{Data: aws.String(htmlBody)},
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("enviando email via SES: %w", err)
	}
	return nil
}
