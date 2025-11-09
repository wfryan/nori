package main

import (
	"github.com/wfryan/nori/nama/internal/rest"
)

func main() {
	rest.InitApi()

	// accountsRes, err := simplefin.GetAccounts()
	// if err != nil {
	// 	panic(err)
	// }
	//
	// transactions := []model.Transaction{}
	// for _, account := range accountsRes.Accounts {
	// 	for _, transaction := range account.Transactions {
	// 		id, err := uuid.Parse(transaction.ID[4:])
	// 		if err != nil {
	// 			panic(err)
	// 		}
	//
	// 		ammount, err := strconv.ParseFloat(transaction.Amount, 64)
	// 		if err != nil {
	// 			panic(err)
	// 		}
	//
	// 		transactions = append(transactions, model.Transaction{
	// 			ID:           id,
	// 			Posted:       transaction.Posted,
	// 			Amount:       ammount,
	// 			Description:  transaction.Description,
	// 			Payee:        transaction.Payee,
	// 			Memo:         &transaction.Memo,
	// 			TransactedAt: transaction.TransactedAt,
	// 		})
	// 	}
	//
	// }
	//
	// fmt.Println("Adding", len(transactions), "transactions to database")
	// err = db.AddTransaction(transactions...)
	// if err != nil {
	// 	panic(err)
	// }
}
