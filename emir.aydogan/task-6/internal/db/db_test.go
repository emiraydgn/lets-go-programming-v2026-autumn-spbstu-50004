package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/emiraydgn/lets-go-programming-v2026-autumn-spbstu-50004/emir.aydogan/task-6/internal/db"
)

func TestNamesQueries(t *testing.T) {
	tests := []struct {
		name  string
		query string
		run   func(db.DBService) ([]string, error)
		want  []string
	}{
		{
			name:  "names preserve duplicates",
			query: "SELECT name FROM users",
			run:   db.DBService.GetNames,
			want:  []string{"Ada", "Ada", "Linus"},
		},
		{
			name:  "names with no rows",
			query: "SELECT name FROM users",
			run:   db.DBService.GetNames,
		},
		{
			name:  "distinct names",
			query: "SELECT DISTINCT name FROM users",
			run:   db.DBService.GetUniqueNames,
			want:  []string{"Ada", "Linus"},
		},
		{
			name:  "distinct names with no rows",
			query: "SELECT DISTINCT name FROM users",
			run:   db.DBService.GetUniqueNames,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			t.Cleanup(func() {
				mock.ExpectClose()
				require.NoError(t, conn.Close())
			})

			rows := sqlmock.NewRows([]string{"name"})
			for _, name := range test.want {
				rows.AddRow(name)
			}
			mock.ExpectQuery(test.query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

			got, err := test.run(db.New(conn))
			require.NoError(t, err)
			require.Equal(t, test.want, got)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestNamesQueriesReturnDatabaseError(t *testing.T) {
	tests := []struct {
		name  string
		query string
		run   func(db.DBService) ([]string, error)
	}{
		{
			name:  "get names",
			query: "SELECT name FROM users",
			run:   db.DBService.GetNames,
		},
		{
			name:  "get unique names",
			query: "SELECT DISTINCT name FROM users",
			run:   db.DBService.GetUniqueNames,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			t.Cleanup(func() {
				mock.ExpectClose()
				require.NoError(t, conn.Close())
			})

			queryErr := errors.New("database connection lost")
			mock.ExpectQuery(test.query).WithoutArgs().WillReturnError(queryErr)

			got, err := test.run(db.New(conn))
			require.Nil(t, got)
			require.ErrorIs(t, err, queryErr)
			require.ErrorContains(t, err, "db query")
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
