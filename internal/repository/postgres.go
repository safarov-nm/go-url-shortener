package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("link not found")
	ErrCodeCollision = errors.New("short code collision")
)

type LinkStats struct {
	Code      string `json:"code"`
	URL       string `json:"url"`
	Clicks    int64  `json:"clicks"`
	CreatedAt string `json:"created_at"`
}

type PostgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func (r *PostgresRepo) Save(ctx context.Context, code, url string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO links (code, url) VALUES ($1, $2)`, code, url)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrCodeCollision
		}
		return err
	}
	return nil
}

func (r *PostgresRepo) GetURL(ctx context.Context, code string) (string, error) {
	var url string
	err := r.db.QueryRow(ctx, `SELECT url FROM links WHERE code = $1`, code).Scan(&url)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return url, err
}

func (r *PostgresRepo) IncrementClicks(ctx context.Context, code string) error {
	_, err := r.db.Exec(ctx, `UPDATE links SET clicks = clicks + 1 WHERE code = $1`, code)
	return err
}

func (r *PostgresRepo) GetStats(ctx context.Context, code string) (LinkStats, error) {
	var s LinkStats
	err := r.db.QueryRow(ctx,
		`SELECT code, url, clicks, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"') FROM links WHERE code = $1`,
		code,
	).Scan(&s.Code, &s.URL, &s.Clicks, &s.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return LinkStats{}, ErrNotFound
	}
	return s, err
}
