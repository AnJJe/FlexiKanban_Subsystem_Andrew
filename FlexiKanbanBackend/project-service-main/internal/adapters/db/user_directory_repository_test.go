package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestListProjectParticipantsQueryDoesNotUseDistinctWithLowerOrderBy(t *testing.T) {
	t.Parallel()

	driverName := "user-directory-test-" + uuid.NewString()
	var gotQuery string

	sql.Register(driverName, &recordingQueryDriver{
		queryContext: func(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
			gotQuery = query
			return &recordingRows{
				columns: []string{"id", "name", "avatar_url", "email"},
				values: [][]driver.Value{
					{uuid.NewString(), "Alice", nil, "alice@example.com"},
				},
			}, nil
		},
	})

	conn, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	defer conn.Close()

	repo := &PostgresUserDirectoryRepository{conn: conn}
	items, err := repo.ListProjectParticipants(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("list project participants: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].DisplayName != "Alice" {
		t.Fatalf("unexpected participant: %+v", items[0])
	}
	if strings.Contains(gotQuery, "SELECT DISTINCT u.id, u.name, u.avatar_url, u.email") {
		t.Fatalf("query unexpectedly uses SELECT DISTINCT: %s", gotQuery)
	}
	if !strings.Contains(gotQuery, "ORDER BY LOWER(u.name), LOWER(COALESCE(u.email, '')), u.id") {
		t.Fatalf("query lost expected ordering: %s", gotQuery)
	}
}

type recordingQueryDriver struct {
	queryContext func(context.Context, string, []driver.NamedValue) (driver.Rows, error)
}

func (d *recordingQueryDriver) Open(string) (driver.Conn, error) {
	return &recordingConn{queryContext: d.queryContext}, nil
}

type recordingConn struct {
	queryContext func(context.Context, string, []driver.NamedValue) (driver.Rows, error)
}

func (c *recordingConn) Prepare(string) (driver.Stmt, error) {
	return nil, driver.ErrSkip
}

func (c *recordingConn) Close() error {
	return nil
}

func (c *recordingConn) Begin() (driver.Tx, error) {
	return nil, driver.ErrSkip
}

func (c *recordingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	return c.queryContext(ctx, query, args)
}

func (c *recordingConn) CheckNamedValue(*driver.NamedValue) error {
	return nil
}

type recordingRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func (r *recordingRows) Columns() []string {
	return r.columns
}

func (r *recordingRows) Close() error {
	return nil
}

func (r *recordingRows) Next(dest []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(dest, r.values[r.index])
	r.index++
	return nil
}
