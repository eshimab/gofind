package main

import (
	"gofind/internal/hello"
	"testing"
)

func TestGreet(t *testing.T) {
	expected := "Hello, Tester!"
	result := hello.Greet("Tester")
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
