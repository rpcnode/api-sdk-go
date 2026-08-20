package rpcnode

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

func Sha256Hex(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func HmacSha256Hex(secret, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

func BuildCanonicalString(timestamp int64, method, path, bodyHash string) string {
	normalized := "/" + strings.TrimLeft(path, "/")

	return strings.Join([]string{
		strconv.FormatInt(timestamp, 10),
		strings.ToUpper(strings.TrimSpace(method)),
		normalized,
		bodyHash,
	}, "\n")
}

type SignedRequest struct {
	SignPath    string
	RequestPath string
	Body        string
	Headers     map[string]string
}

// SignRequest builds HMAC headers. timestamp <= 0 uses time.Now().
func SignRequest(apiKey, secret, method, path, body string, timestamp int64) SignedRequest {
	if timestamp <= 0 {
		timestamp = time.Now().Unix()
	}

	raw := strings.TrimSpace(path)
	if raw == "" {
		raw = "/"
	}

	q := strings.Index(raw, "?")
	signPath := raw
	query := ""

	if q >= 0 {
		signPath = raw[:q]
		query = raw[q:]
	}

	signPath = "/" + strings.TrimLeft(signPath, "/")
	requestPath := signPath + query
	methodU := strings.ToUpper(strings.TrimSpace(method))
	bodyHash := Sha256Hex(body)
	canonical := BuildCanonicalString(timestamp, methodU, signPath, bodyHash)
	signature := HmacSha256Hex(secret, canonical)

	headers := map[string]string{
		"X-Api-Key":   strings.TrimSpace(apiKey),
		"X-Timestamp": strconv.FormatInt(timestamp, 10),
		"X-Signature": signature,
	}

	if body != "" {
		headers["Content-Type"] = "application/json"
	}

	return SignedRequest{
		SignPath:    signPath,
		RequestPath: requestPath,
		Body:        body,
		Headers:     headers,
	}
}
