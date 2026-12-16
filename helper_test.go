package main

import (
	"context"
	"html/template"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestServer(t *testing.T) *server {

	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("dbURL is empty")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("Can not connect TestDB : %v", err)
	}
	t.Cleanup(pool.Close)

	_, err = pool.Exec(context.Background(), "TRUNCATE users RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Can not TRUNCATE TestDB : %v", err)
	}

	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		t.Fatalf("Can not parse templates : %v", err)
	}

	return &server{pool: pool, tmpl: tmpl}
}
