package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hlzvadik/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errDB = errors.New("database error")

func newMockDB(t *testing.T) (sqlmock.Sqlmock, db.DBService) {
	t.Helper()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	service := db.New(database)

	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
		_ = database.Close()
	})

	return mock, service
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rows *sqlmock.Rows
		want []string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				AddRow("Bob"),
			want: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mock, service := newMockDB(t)

			mock.ExpectQuery("SELECT name FROM users").
				WillReturnRows(tt.rows)

			got, err := service.GetNames()

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rows *sqlmock.Rows
		want []string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				AddRow("Bob"),
			want: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mock, service := newMockDB(t)

			mock.ExpectQuery("SELECT DISTINCT name FROM users").
				WillReturnRows(tt.rows)

			got, err := service.GetUniqueNames()

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGetNamesQueryError(t *testing.T) {
	t.Parallel()

	mock, service := newMockDB(t)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnError(errDB)

	got, err := service.GetNames()

	require.ErrorIs(t, err, errDB)
	require.Nil(t, got)
	require.ErrorContains(t, err, "db query")
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	t.Parallel()

	mock, service := newMockDB(t)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnError(errDB)

	got, err := service.GetUniqueNames()

	require.ErrorIs(t, err, errDB)
	require.Nil(t, got)
	require.ErrorContains(t, err, "db query")
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	mock, service := newMockDB(t)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).AddRow(nil),
		)

	got, err := service.GetNames()

	require.Error(t, err)
	require.Nil(t, got)
	require.ErrorContains(t, err, "rows scanning")
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	mock, service := newMockDB(t)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).AddRow(nil),
		)

	got, err := service.GetUniqueNames()

	require.Error(t, err)
	require.Nil(t, got)
	require.ErrorContains(t, err, "rows scanning")
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	mock, service := newMockDB(t)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				RowError(0, errDB),
		)

	got, err := service.GetNames()

	require.ErrorIs(t, err, errDB)
	require.Nil(t, got)
	require.ErrorContains(t, err, "rows error")
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	t.Parallel()

	mock, service := newMockDB(t)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				RowError(0, errDB),
		)

	got, err := service.GetUniqueNames()

	require.ErrorIs(t, err, errDB)
	require.Nil(t, got)
	require.ErrorContains(t, err, "rows error")
}

var _ interface {
	Query(string, ...any) (*sql.Rows, error)
} = (*sql.DB)(nil)
