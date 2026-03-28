package user_test

import (
	"log"
	"os"
	"testing"
)

// TestMain runs before all tests for integration test setup.
func TestMain(m *testing.M) {
	// Pre-test initialization: connect to test DB, run migrations
	log.Println("initializing test environment...")
	setupTestDB()

	// Run all tests
	code := m.Run()

	// Post-test cleanup
	log.Println("cleaning up test environment...")
	teardownTestDB()

	os.Exit(code)
}

func setupTestDB() {
	log.Println("setting up test database...")
}

func teardownTestDB() {
	log.Println("tearing down test database...")
}
