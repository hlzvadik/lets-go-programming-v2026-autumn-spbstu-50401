package db

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func newMockDB(t *testing.T) (*sqlmock.Sqlmock, DBService) {
	t.Helper()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, database.Close())
	})

	var mockRef sqlmock.Sqlmock = mock
	service := New(database)

	return &mockRef, service
}

func TestGetNames(t *testing.T) {
	tests := []struct {
		name string
		rows *sqlmock.Rows
		want []string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Anya").
				AddRow("Vanya"),
			want: []string{"Anya", "Vanya"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock, service := newMockDB(t)

			(*mock).ExpectQuery("SELECT name FROM users").
				WillReturnRows(tt.rows)

			got, err := service.GetNames()

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.NoError(t, (*mock).ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	tests := []struct {
		name string
		rows *sqlmock.Rows
		want []string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Anya").
				AddRow("Vanya"),
			want: []string{"Anya", "Vanya"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock, service := newMockDB(t)

			(*mock).ExpectQuery("SELECT DISTINCT name FROM users").
				WillReturnRows(tt.rows)

			got, err := service.GetUniqueNames()

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.NoError(t, (*mock).ExpectationsWereMet())
		})
	}
}
