package services

import (
	"contract-test/models"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestValidateContract_PathStartingWithSlash(t *testing.T) {
	c := &models.Contract{
		ConsumerName:    "c",
		ConsumerVersion: "1",
		ProviderName:    "p",
		Content: models.ContractContent{
			Interactions: []models.Interaction{{
				Request: models.InteractionRequest{Method: "GET", Path: "/users"},
			}},
		},
	}
	if err := ValidateContract(c); err != nil {
		t.Fatalf("path /users should be valid: %v", err)
	}
}

func TestMatchResponseBody_MissingKeyFails(t *testing.T) {
	ok, _ := matchResponseBody(
		map[string]interface{}{"id": 1.0, "name": "a"},
		map[string]interface{}{"id": 1.0},
		&models.Matchers{},
	)
	if ok {
		t.Fatal("missing name key should not match")
	}
}

func TestMatchResponseBody_NilMatchersNoPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("nil matchers panicked: %v", r)
		}
	}()
	ok, err := matchResponseBody(
		map[string]interface{}{"id": 1.0},
		map[string]interface{}{"id": 1.0},
		nil,
	)
	if err != nil || !ok {
		t.Fatalf("matching objects with nil matchers should pass, ok=%v err=%v", ok, err)
	}
}

func TestMatchResponseBody_BadRegexFails(t *testing.T) {
	ok, _ := matchResponseBody(
		map[string]interface{}{"id": "abc"},
		map[string]interface{}{"id": "abc"},
		&models.Matchers{Body: map[string]string{"id": "("}},
	)
	if ok {
		t.Fatal("invalid regex should not match")
	}
}

func TestVerifyWebhookSignature_Sha256Prefix(t *testing.T) {
	secret := "s3cret"
	payload := []byte(`{"ok":true}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !VerifyWebhookSignature(secret, payload, sig) {
		t.Fatal("valid sha256= signature should verify")
	}
}
