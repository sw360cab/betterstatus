package betterstatus

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnmarshallServicesFromFile_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "extra.json")
	body := `{
		"services": [
			{"pronounceable_name": "API", "url": "https://api.example.com"},
			{"pronounceable_name": "WS",  "url": "https://ws.example.com",  "port": "443"}
		]
	}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write tmp file: %v", err)
	}

	svcs, err := UnmarshallServicesFromFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(svcs) != 2 {
		t.Fatalf("len(services) = %d, want 2", len(svcs))
	}
	if svcs[0].Name != "API" || svcs[0].URL != "https://api.example.com" {
		t.Errorf("services[0] = %+v", svcs[0])
	}
	if svcs[1].Port != "443" {
		t.Errorf("services[1].Port = %q, want %q", svcs[1].Port, "443")
	}
}

func TestUnmarshallServicesFromFile_MissingFile(t *testing.T) {
	_, err := UnmarshallServicesFromFile("/definitely/not/here.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestUnmarshallServicesFromFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write tmp file: %v", err)
	}
	if _, err := UnmarshallServicesFromFile(path); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
