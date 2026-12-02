package dynamodb

import "testing"

func TestClassifyPartiQLRead(t *testing.T) {
	cases := []string{
		"SELECT * FROM \"t\"",
		"  select id FROM items",
		"-- comment\nSELECT 1",
		"/* block */ SELECT * FROM \"x\"",
	}
	for _, stmt := range cases {
		if !PartiQLIsReadOnly(stmt) {
			t.Fatalf("want read for %q", stmt)
		}
		if PartiQLIsWrite(stmt) {
			t.Fatalf("want not write for %q", stmt)
		}
	}
}

func TestClassifyPartiQLWrite(t *testing.T) {
	cases := []string{
		"INSERT INTO \"t\" VALUE {'id': 'a'}",
		"UPDATE \"t\" SET foo='bar' WHERE id='a'",
		"DELETE FROM \"t\" WHERE id='a'",
		"  -- c\n  DELETE FROM t",
	}
	for _, stmt := range cases {
		if !PartiQLIsWrite(stmt) {
			t.Fatalf("want write for %q", stmt)
		}
		if PartiQLIsReadOnly(stmt) {
			t.Fatalf("want not read for %q", stmt)
		}
	}
}