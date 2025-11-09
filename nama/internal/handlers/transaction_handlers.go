package handlers

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/wfryan/nori/nama/internal/db"
)

type Transaction struct {
	Id           string  `json:"id"`
	Amount       float64 `json:"amount"`
	TransactedAt int64   `json:"transacted_at"`
	Description  string  `json:"description"`
	Payee        string  `json:"payee"`
	Posted       int64   `json:"posted"`
	Memo         *string `json:"memo,omitempty"`
}

func GetTransactions(c *fiber.Ctx) error {
	startTsStr := c.Query("startDate", "0")
	startTs, err := strconv.ParseInt(startTsStr, 10, 64)
	if err != nil {
		return err
	}

	startDate := time.UnixMilli(startTs)
	fmt.Printf("Fetching transactions since %s\n", startDate.String())

	transactions, err := db.GetTransactions(db.TransactionFilter{StartDate: startDate})
	if err != nil {
		return err
	}

	responses := make([]Transaction, len(transactions))
	for i, t := range transactions {
		responses[i] = Transaction{
			Id:           t.ID.String(),
			Amount:       t.Amount,
			TransactedAt: t.TransactedAt,
			Description:  t.Description,
			Payee:        t.Payee,
			Posted:       t.Posted,
			Memo:         t.Memo,
		}
	}

	err = c.JSON(responses)
	if err != nil {
		return err
	}

	return nil
}
