package models

import (
	"context"
	"database/sql"
)

type Models struct {
	Users           UserModel
	Invoices        InvoiceModel
	InvoicesV2      InvoiceV2Model
	Products        ProductModel
	PriceCategories PriceCategoryModel
	Consumptions    ConsumptionModel
	Comments        CommentModel
	Activities      ActivityModel
}

func New(db *sql.DB) Models {
	return Models{
		Users:           UserModel{DB: db},
		Invoices:        InvoiceModel{DB: db},
		InvoicesV2:      InvoiceV2Model{DB: db},
		Products:        ProductModel{DB: db},
		PriceCategories: PriceCategoryModel{DB: db},
		Consumptions:    ConsumptionModel{DB: db},
		Comments:        CommentModel{DB: db},
		Activities:      ActivityModel{DB: db},
	}
}

type DBTX interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type DBTXContext interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
