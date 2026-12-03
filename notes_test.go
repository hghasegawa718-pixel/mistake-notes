package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

func TestPostBlankTitleRejected(t *testing.T) {
	dsn := fmt.Sprintf(
		"postgres://notes_user:%s@127.0.0.1:5432/notes_practice?sslmode=disable",
		os.Getenv("NOTES_DB_PASSWORD"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}

	var before int
	if err := db.QueryRow("SELECT COUNT(*) FROM notes").Scan(&before); err != nil {
		t.Fatal(err)
	}

	router := newRouter(db)

	body := `{"title":"   ","topic":"CSS"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/notes",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want status 400, got %d", rr.Code)
	}

	responseBody := rr.Body.String()
	if !strings.Contains(responseBody, "标题不能为空") {
		t.Fatalf("want error text contains 标题不能为空, got %s", responseBody)
	}

	var after int
	if err := db.QueryRow("SELECT COUNT(*) FROM notes").Scan(&after); err != nil {
		t.Fatal(err)
	}

	if after != before {
		t.Fatalf("database count changed: before=%d, after=%d", before, after)
	}
}
