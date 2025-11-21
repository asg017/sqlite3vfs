package sqlite3vfs

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	_ "github.com/mattn/go-sqlite3"
)

func TestSqlite3vfs(t *testing.T) {

	vfs := newTempVFS()

	vfsName := "tmpfs"
	err := RegisterVFS(vfsName, vfs)
	if err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", fmt.Sprintf("foo.db?vfs=%s", vfsName))
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS foo (
id text NOT NULL PRIMARY KEY,
title text
)`)
	if err != nil {
		t.Fatal(err)
	}

	rows := []FooRow{
		{
			ID:    "415",
			Title: "romantic-swell",
		},
		{
			ID:    "610",
			Title: "ironically-gnarl",
		},
		{
			ID:    "768",
			Title: "biophysicist-straddled",
		},
	}

	for _, row := range rows {
		_, err = db.Exec(`INSERT INTO foo (id, title) values (?, ?)`, row.ID, row.Title)
		if err != nil {
			t.Fatal(err)
		}
	}

	rowIter, err := db.Query(`SELECT id, title from foo order by id`)
	if err != nil {
		t.Fatal(err)
	}

	var gotRows []FooRow

	for rowIter.Next() {
		var row FooRow
		err = rowIter.Scan(&row.ID, &row.Title)
		if err != nil {
			t.Fatal(err)
		}
		gotRows = append(gotRows, row)
	}
	err = rowIter.Close()
	if err != nil {
		t.Fatal(err)
	}

	if !cmp.Equal(rows, gotRows) {
		t.Fatal(cmp.Diff(rows, gotRows))
	}

	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}

	// reopen db
	db, err = sql.Open("sqlite3", fmt.Sprintf("foo.db?vfs=%s", vfsName))
	if err != nil {
		t.Fatal(err)
	}

	rowIter, err = db.Query(`SELECT id, title from foo order by id`)
	if err != nil {
		t.Fatal(err)
	}

	gotRows = gotRows[:0]

	for rowIter.Next() {
		var row FooRow
		err = rowIter.Scan(&row.ID, &row.Title)
		if err != nil {
			t.Fatal(err)
		}
		gotRows = append(gotRows, row)
	}
	err = rowIter.Close()
	if err != nil {
		t.Fatal(err)
	}

	if !cmp.Equal(rows, gotRows) {
		t.Fatal(cmp.Diff(rows, gotRows))
	}

	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
}

type FooRow struct {
	ID    string
	Title string
}

func TestCustomPragma(t *testing.T) {
	vfs := newTempVFS()

	vfsName := "tmpfs_pragma"
	err := RegisterVFS(vfsName, vfs)
	if err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", fmt.Sprintf("pragma_test.db?vfs=%s", vfsName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Test the custom "foo" pragma
	rows, err := db.Query("PRAGMA foo")
	if err != nil {
		t.Fatalf("Failed to execute PRAGMA foo: %v", err)
	}
	defer rows.Close()

	if !rows.Next() {
		t.Fatal("Expected PRAGMA foo to return a result")
	}

	var result string
	err = rows.Scan(&result)
	if err != nil {
		t.Fatalf("Failed to scan result: %v", err)
	}

	expected := "bar"
	if result != expected {
		t.Fatalf("Expected PRAGMA foo to return %q, got %q", expected, result)
	}

	if rows.Next() {
		t.Fatal("Expected only one result from PRAGMA foo")
	}

	// Test that built-in pragmas still work (should return NOTFOUND and be handled by SQLite)
	rows2, err := db.Query("PRAGMA user_version")
	if err != nil {
		t.Fatalf("Failed to execute built-in PRAGMA: %v", err)
	}
	defer rows2.Close()

	if !rows2.Next() {
		t.Fatal("Expected PRAGMA user_version to return a result")
	}

	var version int
	err = rows2.Scan(&version)
	if err != nil {
		t.Fatalf("Failed to scan user_version: %v", err)
	}

	// Default user_version is 0
	if version != 0 {
		t.Fatalf("Expected user_version to be 0, got %d", version)
	}
}
