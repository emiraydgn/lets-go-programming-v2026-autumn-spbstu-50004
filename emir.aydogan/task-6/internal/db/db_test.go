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

func TestNamesQueriesReturnRowErrors(t *testing.T) {
	queries := []struct {
		name  string
		query string
		run   func(db.DBService) ([]string, error)
	}{
		{"get names", "SELECT name FROM users", db.DBService.GetNames},
		{"get unique names", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	for _, query := range queries {
		t.Run(query.name, func(t *testing.T) {
			readErr := errors.New("row read interrupted")
			tests := []struct {
				name  string
				rows  *sqlmock.Rows
				want  string
				cause error
			}{
				{
					name: "null name",
					rows: sqlmock.NewRows([]string{"name"}).AddRow(nil),
					want: "rows scanning",
				},
				{
					name:  "second row fails",
					rows:  sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Linus").RowError(1, readErr),
					want:  "rows error",
					cause: readErr,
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
					mock.ExpectQuery(query.query).WithoutArgs().WillReturnRows(test.rows).RowsWillBeClosed()

					got, err := query.run(db.New(conn))
					require.Nil(t, got)
					require.ErrorContains(t, err, test.want)
					if test.cause != nil {
						require.ErrorIs(t, err, test.cause)
					}
					require.NoError(t, mock.ExpectationsWereMet())
				})
			}
		})
	}
}
