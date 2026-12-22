package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	got, err := GetAPIKey(http.Header{"Authorization": {"ApiKey secret"}})
	if err != nil || got != "secret" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestGetAPIKeyNoHeader(t *testing.T) {
	if _, err := GetAPIKey(http.Header{}); err == nil {
		t.Fatal("expected an error")
	}
}
