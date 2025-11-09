package db

import (
	"time"

	. "github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/wfryan/nori/nama/internal/db/gen/nori/public/table"

	"github.com/wfryan/nori/nama/internal/db/gen/nori/public/model"

	_ "github.com/lib/pq"
)

func GetTransactionByID(id uuid.UUID) (*model.Transaction, error) {
	db, err := connectDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	stmt := SELECT(Transaction.AllColumns).FROM(Transaction).WHERE(Transaction.ID.EQ(String(id.String()))).LIMIT(1)
	transaction := &model.Transaction{}
	err = stmt.Query(db, transaction)
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

type TransactionFilter struct {
	StartDate time.Time
	EndDate   time.Time
}

func GetTransactions(filter TransactionFilter) ([]*model.Transaction, error) {
	db, err := connectDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	stmt := SELECT(Transaction.AllColumns).FROM(Transaction)
	if !filter.StartDate.IsZero() {
		stmt = stmt.WHERE(Transaction.TransactedAt.GT_EQ(Int(filter.StartDate.Unix())))
	}
	if !filter.EndDate.IsZero() {
		stmt = stmt.WHERE(Transaction.TransactedAt.LT_EQ(Int(filter.EndDate.Unix())))
	}

	transactions := []*model.Transaction{}
	err = stmt.Query(db, &transactions)
	if err != nil {
		return nil, err
	}

	return transactions, nil
}

func AddTransaction(transaction ...model.Transaction) error {
	db, err := connectDB()
	if err != nil {
		return err
	}
	defer db.Close()

	stmt := Transaction.INSERT(Transaction.AllColumns).MODELS(transaction).ON_CONFLICT().DO_NOTHING()

	_, err = stmt.Exec(db)
	if err != nil {
		return err
	}

	return nil
}
