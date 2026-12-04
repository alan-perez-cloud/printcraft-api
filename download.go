package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func handleDownload(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		http.NotFound(w, r)
		return
	}

	var fileURL string
	err := db.QueryRow(context.Background(),
		`SELECT j.file_url
		 FROM orders o
		 JOIN pdf_jobs j ON j.order_id = o.id
		 WHERE o.download_token = $1::uuid AND o.status = 'paid' AND j.status = 'done'`,
		token,
	).Scan(&fileURL)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	presignedURL, err := presignDownload(fileURL, time.Hour)
	if err != nil {
		fmt.Printf("Error generando presigned URL para %s: %v\n", fileURL, err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, presignedURL, http.StatusFound)
}

func presignDownload(key string, expiry time.Duration) (string, error) {
	ctx := context.Background()
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("cargando config aws: %w", err)
	}

	bucket := os.Getenv("S3_BUCKET")
	if bucket == "" {
		bucket = "printcraft-pdfs-alan"
	}

	client := s3.NewFromConfig(cfg)
	presigner := s3.NewPresignClient(client)

	req, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", fmt.Errorf("presignando URL: %w", err)
	}
	return req.URL, nil
}
