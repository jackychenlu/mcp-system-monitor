package main

import "testing"

func TestHandleToolCallUnknown(t *testing.T) {
	resp := handleToolCall(ToolCall{Name: "nope", Arguments: map[string]interface{}{}})
	if resp.Status != "error" {
		t.Fatalf("expected error, got %q", resp.Status)
	}
}

func TestHandleToolCallMemory(t *testing.T) {
	resp := handleToolCall(ToolCall{Name: "get_memory_info", Arguments: map[string]interface{}{}})
	if resp.Status != "success" {
		t.Fatalf("expected success, got %q (%s)", resp.Status, resp.Error)
	}
}
