package database_test

import (
	"context"
	"strings"
	"testing"

	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/database/dbtest"
)

func TestBadAddressIsNotRepeated(t *testing.T) {
	_, err := database.Open("postgresql://user:topsecret@host:notaport/db")
	if err == nil || strings.Contains(err.Error(), "topsecret") {
		t.Errorf("error = %v, want one without the password", err)
	}
}

func TestWithoutAddress(t *testing.T) {
	db, err := database.Open("")
	if err != nil {
		t.Fatal(err)
	}
	db.Run(context.Background(), func(context.Context) { t.Error("became ready without a database") })
	if db.Ready() {
		t.Error("ready without a database")
	}
}

func TestMigrationsCanRunAgain(t *testing.T) {
	dbtest.Open(t)
	dbtest.Open(t)
}
