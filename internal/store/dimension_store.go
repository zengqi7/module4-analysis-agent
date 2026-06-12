package store

import (
	"context"
	"database/sql"
	"fmt"
)

type DimensionStore struct {
	db *sql.DB
}

var dimensionBootstrapStatements = []string{
	`INSERT INTO dim_departments (dept_id, dept_name)
	VALUES ('unknown', 'unknown')
	ON DUPLICATE KEY UPDATE dept_name = VALUES(dept_name)`,
	`INSERT INTO dim_users (user_id, user_name, dept_id)
	SELECT DISTINCT al.user_id, al.user_id, 'unknown'
	FROM alert_logs al
	WHERE al.user_id IS NOT NULL AND al.user_id <> ''
	ON DUPLICATE KEY UPDATE
		user_name = COALESCE(NULLIF(dim_users.user_name, ''), VALUES(user_name)),
		dept_id = COALESCE(NULLIF(dim_users.dept_id, ''), VALUES(dept_id))`,
	`INSERT INTO dim_hosts (host_id, host_name, owner_user_id)
	SELECT DISTINCT al.host_id, al.host_id, NULLIF(al.user_id, '')
	FROM alert_logs al
	WHERE al.host_id IS NOT NULL AND al.host_id <> ''
	ON DUPLICATE KEY UPDATE
		host_name = COALESCE(NULLIF(dim_hosts.host_name, ''), VALUES(host_name)),
		owner_user_id = COALESCE(dim_hosts.owner_user_id, VALUES(owner_user_id))`,
}

func NewDimensionStore(db *sql.DB) *DimensionStore {
	return &DimensionStore{db: db}
}

func (s *DimensionStore) Bootstrap(ctx context.Context) error {
	for _, stmt := range dimensionBootstrapStatements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("bootstrap dimensions: %w", err)
		}
	}
	return nil
}
