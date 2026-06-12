package service

import "testing"

func TestMaskRowsForViewer(t *testing.T) {
	rows := []map[string]any{{
		"event_id":  "evt_1",
		"user_id":   "user_1",
		"file_path": "C:/Users/A/Desktop/customer.xlsx",
		"target":    "internal.company.com/path",
	}}

	masked := maskRowsForRole(rows, "viewer")
	if _, ok := masked[0]["event_id"]; ok {
		t.Fatalf("viewer should not see event_id")
	}
	if _, ok := masked[0]["file_path"]; ok {
		t.Fatalf("viewer should not see file_path")
	}
}

func TestMaskRowsForAnalyst(t *testing.T) {
	rows := []map[string]any{{
		"user_name": "张三",
		"file_path": "C:/Users/A/Desktop/customer.xlsx",
		"target":    "user@example.com",
	}}

	masked := maskRowsForRole(rows, "analyst")
	if masked[0]["user_name"] == "张三" {
		t.Fatalf("analyst user_name should be masked")
	}
	if masked[0]["file_path"] == "C:/Users/A/Desktop/customer.xlsx" {
		t.Fatalf("analyst file_path should be masked")
	}
	if masked[0]["target"] == "user@example.com" {
		t.Fatalf("analyst target should be masked")
	}
}
