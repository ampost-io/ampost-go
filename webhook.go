package ampost

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

// WebhookSignatureTolerance is how old a webhook timestamp [VerifyWebhookSignature] still accepts.
const WebhookSignatureTolerance = 5 * time.Minute

// VerifyWebhookSignature checks a webhook request from Ampost. Pass the raw body as received (before
// any JSON decoding), the Ampost-Timestamp and Ampost-Signature headers and the webhook's secret.
//
// Ampost-Signature is "sha256=" plus the hex HMAC-SHA256 of "<timestamp>.<raw body>" with the secret.
// A timestamp more than [WebhookSignatureTolerance] away from now is refused, so a captured request
// cannot be replayed later.
//
//	body, _ := io.ReadAll(r.Body)
//	if !ampost.VerifyWebhookSignature(body, r.Header.Get("Ampost-Timestamp"),
//		r.Header.Get("Ampost-Signature"), os.Getenv("AMPOST_WEBHOOK_SECRET")) {
//		http.Error(w, "bad signature", http.StatusUnauthorized)
//		return
//	}
func VerifyWebhookSignature(body []byte, timestamp, signature, secret string) bool {
	return verifyWebhookSignature(body, timestamp, signature, secret, time.Now())
}

func verifyWebhookSignature(body []byte, timestamp, signature, secret string, now time.Time) bool {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || signature == "" {
		return false
	}
	age := now.Sub(time.Unix(seconds, 0))
	if age > WebhookSignatureTolerance || age < -WebhookSignatureTolerance {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
