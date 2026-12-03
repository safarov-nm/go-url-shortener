package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/url"
	"time"

	"url-shortener/internal/repository"
)

var (
	ErrInvalidURL = errors.New("invalid http(s) URL")
	ErrNotFound   = repository.ErrNotFound
)

type Storage interface {
	Save(ctx context.Context, code, rawURL string) error
	GetURL(ctx context.Context, code string) (string, error)
	IncrementClicks(ctx context.Context, code string) error
	GetStats(ctx context.Context, code string) (repository.LinkStats, error)
}

type Cache interface {
	Get(ctx context.Context, code string) (string, bool, error)
	Set(ctx context.Context, code, rawURL string) error
}

type LinkService struct {
	repo  Storage
	cache Cache
	log   *slog.Logger
}

func NewLinkService(repo Storage, cache Cache, log *slog.Logger) *LinkService {
	return &LinkService{
		repo:  repo,
		cache: cache,
		log:   log,
	}
}

func (s *LinkService) Create(ctx context.Context, rawURL string) (string, error) {
	if !isValidURL(rawURL) {
		return "", ErrInvalidURL
	}

	// До 5 попыток генерации уникального кода при коллизии
	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateCode(4) // 4 байта = 8 hex символов
		if err != nil {
			return "", err
		}

		err = s.repo.Save(ctx, code, rawURL)
		if errors.Is(err, repository.ErrCodeCollision) {
			s.log.Warn("code collision detected, retrying", "code", code)
			continue
		}
		if err != nil {
			return "", err
		}

		if cacheErr := s.cache.Set(ctx, code, rawURL); cacheErr != nil {
			s.log.Warn("failed to cache new link", "error", cacheErr)
		}
		return code, nil
	}

	return "", errors.New("failed to generate unique code after retries")
}

func (s *LinkService) Resolve(ctx context.Context, code string) (string, error) {
	// Ищем в кэше Redis
	if cachedURL, found, err := s.cache.Get(ctx, code); err == nil && found {
		s.trackClickAsync(code)
		return cachedURL, nil
	} else if err != nil {
		s.log.Warn("redis get failed, falling back to db", "error", err)
	}

	// Если в кэше нет — идём в PostgreSQL
	targetURL, err := s.repo.GetURL(ctx, code)
	if err != nil {
		return "", err
	}

	// Сохраняем в кэш и асинхронно обновляем счётчик кликов
	if cacheErr := s.cache.Set(ctx, code, targetURL); cacheErr != nil {
		s.log.Warn("redis set failed", "error", cacheErr)
	}
	s.trackClickAsync(code)

	return targetURL, nil
}

func (s *LinkService) Stats(ctx context.Context, code string) (repository.LinkStats, error) {
	return s.repo.GetStats(ctx, code)
}

func (s *LinkService) trackClickAsync(code string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := s.repo.IncrementClicks(ctx, code); err != nil {
			s.log.Error("failed to increment clicks", "code", code, "error", err)
		}
	}()
}

func isValidURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func generateCode(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
