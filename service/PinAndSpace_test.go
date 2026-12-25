package service

import (
	"net/http"
	"testing"
	"time"
)

func TestPINHashAndVerify(t *testing.T) {
	hash, salt, err := HashPIN("9876")
	if err != nil {
		t.Fatalf("HashPIN error: %v", err)
	}
	if hash == "" || salt == "" || hash == "9876" {
		t.Fatalf("unexpected hash/salt output")
	}
	if !VerifyPIN("9876", hash, salt) {
		t.Errorf("VerifyPIN failed for correct PIN")
	}
	if VerifyPIN("0000", hash, salt) {
		t.Errorf("VerifyPIN accepted wrong PIN")
	}
}

func TestCheckSpacePinAndDelete(t *testing.T) {
	id, err := Create_space_with_pin("Secret Room", "1234")
	if err != nil {
		t.Fatalf("Create_space_with_pin failed: %v", err)
	}

	exists, hasPin, valid := CheckSpacePin(id, "wrong")
	if !exists || !hasPin || valid {
		t.Fatalf("expected exists=true hasPin=true valid=false, got %v %v %v", exists, hasPin, valid)
	}

	exists, hasPin, valid = CheckSpacePin(id, "1234")
	if !exists || !hasPin || !valid {
		t.Fatalf("expected exists=true hasPin=true valid=true, got %v %v %v", exists, hasPin, valid)
	}

	if !DeleteSpace(id, "test") {
		t.Fatalf("DeleteSpace returned false")
	}
	exists, _, _ = CheckSpacePin(id, "1234")
	if exists {
		t.Fatalf("space should not exist after DeleteSpace")
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(2, 200*time.Millisecond)
	if !rl.Allow("k1") || !rl.Allow("k1") {
		t.Fatalf("first two requests should be allowed")
	}
	if rl.Allow("k1") {
		t.Fatalf("third request should be rate limited")
	}
	if !rl.Allow("k2") {
		t.Fatalf("different key should be allowed")
	}
}

func TestGetIPBehindCaddyProxy(t *testing.T) {
	req := &http.Request{
		RemoteAddr: "127.0.0.1:54321",
		Header: http.Header{
			"X-Forwarded-For": []string{"203.0.113.42, 10.0.0.1"},
		},
	}
	if got := GetIP(req); got != "203.0.113.42" {
		t.Errorf("expected client IP 203.0.113.42 behind loopback proxy, got %q", got)
	}

	// Public remote addr must NOT trust spoofed X-Forwarded-For
	reqPublic := &http.Request{
		RemoteAddr: "198.51.100.5:12345",
		Header: http.Header{
			"X-Forwarded-For": []string{"1.2.3.4"},
		},
	}
	if got := GetIP(reqPublic); got != "198.51.100.5" {
		t.Errorf("expected direct public IP 198.51.100.5, got %q", got)
	}
}
