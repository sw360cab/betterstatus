package betterstatus

import (
	"strings"
	"testing"
)

func TestGoMonitorPayload_GetUrlFromTemplate(t *testing.T) {
	gp := GoMonitorPayload{
		Name: "RPC Node HTTP",
		URL:  "https://rpc.{{.FQDN}}/health",
	}
	if err := gp.GetUrlFromTemplate(GoServiceDomain{FQDN: "example.com"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://rpc.example.com/health"
	if gp.URL != want {
		t.Errorf("URL = %q, want %q", gp.URL, want)
	}
}

func TestGoMonitorPayload_GetUrlFromTemplate_InvalidTemplate(t *testing.T) {
	gp := GoMonitorPayload{URL: "https://rpc.{{.FQDN/health"}
	err := gp.GetUrlFromTemplate(GoServiceDomain{FQDN: "example.com"})
	if err == nil {
		t.Fatal("expected error for malformed template, got nil")
	}
}

func TestGoMonitorPayload_ApplyPrefix(t *testing.T) {
	gp := GoMonitorPayload{Name: "RPC Node HTTP"}
	got := gp.ApplyPrefix("my-net").Name
	want := "my-net - RPC Node HTTP"
	if got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
}

func TestCollectServices_TemplatesPredefinedServices(t *testing.T) {
	services, err := collectServices("example.com", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(services) == 0 {
		t.Fatal("expected at least one predefined service")
	}
	for _, s := range services {
		if strings.Contains(s.URL, "{{") {
			t.Errorf("service %q has unrendered template: %q", s.Name, s.URL)
		}
		if !strings.Contains(s.URL, "example.com") {
			t.Errorf("service %q URL %q missing FQDN", s.Name, s.URL)
		}
	}
}

func TestCollectServices_MissingAdditionalFile(t *testing.T) {
	_, err := collectServices("example.com", "/nonexistent/path/to/file.json")
	if err == nil {
		t.Fatal("expected error for missing additional services file, got nil")
	}
}
