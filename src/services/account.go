
package services

import (
    "database/sql"
    "account-service/src/models"
)

func CreateAccount(db *sql.DB, account models.Account) error {
    _, err := db.Exec("INSERT INTO accounts (customer_id, name, balance, status) VALUES ($1, $2, $3, $4)",
        account.CustomerID, account.Name, account.Balance, account.Status)
    return err
}

func UpdateAccountStatus(db *sql.DB, id int, status string) error {
    _, err := db.Exec("UPDATE accounts SET status=$1 WHERE id=$2", status, id)
    return err
}

func CloseAccount(db *sql.DB, id int) error {
    _, err := db.Exec("UPDATE accounts SET status='CLOSED' WHERE id=$1", id)
    return err
}

func GetAccountBalance(db *sql.DB, id int) (float64, error) {
    var balance float64
    err := db.QueryRow("SELECT balance FROM accounts WHERE id=$1", id).Scan(&balance)
    return balance, err
}
