package postgres

import "testing"

func TestJSONPathExpr(t *testing.T) {
	for field, want := range map[string]string{
		"value":    "->>'value'",
		"a.b.c":    "->'a'->'b'->>'c'",
		"it's.o'k": "->'it''s'->>'o''k'",
	} {
		if got := jsonPathExpr(field); got != want {
			t.Errorf("%s: %s, want %s", field, got, want)
		}
	}
}

func TestDSN(t *testing.T) {
	for _, tc := range []struct{ url, user, pass, want string }{
		{"postgres://h:5432/db", "", "", "postgres://h:5432/db"},
		{"postgres://h:5432/db", "u", "p@ss&x", "postgres://u:p%40ss&x@h:5432/db"},
		{"jdbc:postgresql://h/db?sslmode=disable", "u", "", "postgresql://u@h/db?sslmode=disable"},
	} {
		if got := DSN(tc.url, tc.user, tc.pass); got != tc.want {
			t.Errorf("%s, want %s", got, tc.want)
		}
	}
}
