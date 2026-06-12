package store

import (
	"strings"
	"testing"
)

func TestDimensionBootstrapSQLContracts(t *testing.T) {
	expectedSnippets := []string{
		"INSERT INTO dim_departments",
		"INSERT INTO dim_users",
		"SELECT DISTINCT al.user_id, al.user_id, 'unknown'",
		"INSERT INTO dim_hosts",
		"SELECT DISTINCT al.host_id, al.host_id, NULLIF(al.user_id, '')",
	}

	joined := strings.Join(dimensionBootstrapStatements, "\n")
	for _, snippet := range expectedSnippets {
		if !strings.Contains(joined, snippet) {
			t.Fatalf("expected bootstrap statements to contain %q", snippet)
		}
	}
}
