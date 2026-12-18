package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"testing"
	"time"
)

func sign(key []byte, id, ts, body string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(id + "." + ts + "." + body))
	return "v1," + base64.StdEncoding.EncodeToString(m.Sum(nil))
}

func TestVerifyPolarSignature(t *testing.T) {
	raw := []byte("supersecretkey-1234567890")
	secret := "whsec_" + base64.StdEncoding.EncodeToString(raw)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	body := `{"type":"order.paid"}`

	if !verifyPolarSignature(secret, "msg_1", ts, sign(raw, "msg_1", ts, body), []byte(body)) {
		t.Fatal("firma estándar (clave decodificada) rechazada")
	}
	if !verifyPolarSignature(secret, "msg_1", ts, "v1,xxx "+sign([]byte(secret), "msg_1", ts, body), []byte(body)) {
		t.Fatal("firma antigua (bytes del secreto) rechazada")
	}
	if verifyPolarSignature(secret, "msg_1", ts, sign(raw, "msg_1", ts, body), []byte(body+" ")) {
		t.Fatal("aceptó un cuerpo alterado")
	}
	old := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	if verifyPolarSignature(secret, "msg_1", old, sign(raw, "msg_1", old, body), []byte(body)) {
		t.Fatal("aceptó un webhook vencido")
	}
}
