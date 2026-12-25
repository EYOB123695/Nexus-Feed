// Package dbtest gives tests a real PostgreSQL database.
package dbtest

import (
	"context"
	"os"
	"testing"
	"time"

	"nexus-feed/backend/pkg/database"
)

// Open returns a ready database, or skips the test when TEST_DATABASE_URL is not set.
func Open(t *testing.T) *database.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := database.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ready, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		db.Run(ctx, func(context.Context) { close(ready) })
	}()
	t.Cleanup(func() { cancel(); <-done })
	select {
	case <-ready:
	case <-time.After(10 * time.Second):
		t.Fatal("the database did not become ready")
	}
	return db
}
