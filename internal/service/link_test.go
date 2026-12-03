package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"url-shortener/internal/repository"
)

type mockStorage struct {
	data map[string]string
}

func (m *mockStorage) Save(_ context.Context, code, rawURL string) error {
	if _, exists := m.data[code]; exists {
		return repository.ErrCodeCollision
	}
	m.data[code] = rawURL
	return nil
}

func (m *mockStorage) GetURL(_ context.Context, code string) (string, error) {
	u, ok := m.data[code]
	if !ok {
		return "", repository.ErrNotFound
	}
	return u, nil
}

func (m *mockStorage) IncrementClicks(_ context.Context, _ string) error { return nil }
func (m *mockStorage) GetStats(_ context.Context, code string) (repository.LinkStats, error) {
	return repository.LinkStats{Code: code, URL: m.data[code]}, nil
}

type mockCache struct {
	data map[string]string
}

func (m *mockCache) Get(_ context.Context, code string) (string, bool, error) {
	u, ok := m.data[code]
	return u, ok, nil
}

func (m *mockCache) Set(_ context.Context, code, rawURL string) error {
	m.data[code] = rawURL
	return nil
}

func TestLinkService_CreateAndResolve(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := &mockStorage{data: make(map[string]string)}
	cache := &mockCache{data: make(map[string]string)}
	svc := NewLinkService(repo, cache, logger)

	ctx := context.Background()

	// Проверка невалидного URL
	if _, err := svc.Create(ctx, "not-a-valid-url"); err == nil {
		t.Fatal("expected error for invalid URL, got nil")
	}

	// Успешное создание ссылки
	target := "https://yandex.ru"
	code, err := svc.Create(ctx, target)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(code) != 8 {
		t.Fatalf("expected 8-char code, got %q", code)
	}

	// Проверка резолва (редиректа)
	gotURL, err := svc.Resolve(ctx, code)
	if err != nil {
		t.Fatalf("unexpected resolve error: %v", err)
	}
	if gotURL != target {
		t.Fatalf("expected %q, got %q", target, gotURL)
	}
}
