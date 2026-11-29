package viewmodels

import "database/sql"

type Models struct {
	Activities ActivityViewModel
}

func New(db *sql.DB) Models {
	return Models{
		Activities: ActivityViewModel{db},
	}
}

type DBTX interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}
