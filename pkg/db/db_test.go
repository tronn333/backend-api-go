package db

import (
	"errors"
	"testing"
	"time"
)

func TestPingWithRetry_RetriesUntilSuccess(t *testing.T) {
	attempts := 0
	err := pingWithRetry(3, 5*time.Millisecond, func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary failure")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected retry loop to succeed, got %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestPingWithRetry_StopsAfterMaxAttempts(t *testing.T) {
	attempts := 0
	err := pingWithRetry(2, 5*time.Millisecond, func() error {
		attempts++
		return errors.New("temporary failure")
	})
	if err == nil {
		t.Fatal("expected an error after exhausting retries")
	}
	if attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}
}
