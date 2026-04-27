package betterstatus

import (
	"encoding/json"
	"testing"
)

func TestCreateMonitorPayload_MarshalJSON_AppliesDefaults(t *testing.T) {
	cmp := CreateMonitorPayload{
		Name: "RPC",
		URL:  "https://rpc.example.com/health",
	}
	raw, err := json.Marshal(cmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if out["monitor_type"] != "status" {
		t.Errorf("monitor_type = %v, want %q", out["monitor_type"], "status")
	}
	if out["check_frequency"].(float64) != 180 {
		t.Errorf("check_frequency = %v, want 180", out["check_frequency"])
	}
	if out["recovery_period"].(float64) != 60 {
		t.Errorf("recovery_period = %v, want 60", out["recovery_period"])
	}
	if out["email"] != true {
		t.Errorf("email = %v, want true", out["email"])
	}
	if out["paused"] != true {
		t.Errorf("paused = %v, want true", out["paused"])
	}
	if out["pronounceable_name"] != "RPC" {
		t.Errorf("pronounceable_name = %v, want %q", out["pronounceable_name"], "RPC")
	}
}

func TestCreateMonitorPayload_MarshalJSON_PreservesProvidedValues(t *testing.T) {
	cmp := CreateMonitorPayload{
		Name:           "RPC",
		URL:            "https://rpc.example.com/health",
		MonitorType:    "expected_status_code",
		CheckFrequency: 30,
		RecoveryPeriod: 10,
	}
	raw, err := json.Marshal(cmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["monitor_type"] != "expected_status_code" {
		t.Errorf("monitor_type overwritten: %v", out["monitor_type"])
	}
	if out["check_frequency"].(float64) != 30 {
		t.Errorf("check_frequency overwritten: %v", out["check_frequency"])
	}
}

func TestCreateMonitorGroupPayload_MarshalJSON_AppliesDefaults(t *testing.T) {
	cmgp := CreateMonitorGroupPayload{Name: "Group"}
	raw, err := json.Marshal(cmgp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["sort_index"].(float64) != 1 {
		t.Errorf("sort_index = %v, want 1", out["sort_index"])
	}
	if out["paused"] != true {
		t.Errorf("paused = %v, want true", out["paused"])
	}
	if out["name"] != "Group" {
		t.Errorf("name = %v, want %q", out["name"], "Group")
	}
}

func TestCreateStatusPageResourcePayload_MarshalJSON_AppliesDefaults(t *testing.T) {
	csp := CreateStatusPageResourcePayload{
		PublicName: "RPC",
		ResourceID: "abc",
	}
	raw, err := json.Marshal(csp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["resource_type"] != "Monitor" {
		t.Errorf("resource_type = %v, want %q", out["resource_type"], "Monitor")
	}
	if out["widget_type"] != "history" {
		t.Errorf("widget_type = %v, want %q", out["widget_type"], "history")
	}
}
