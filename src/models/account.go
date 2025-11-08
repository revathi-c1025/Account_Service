
package models

import "time"

type Account struct {
    ID          int       `json:"id"`
    CustomerID  int       `json:"customer_id"`
    Name        string    `json:"name"`
    Balance     float64   `json:"balance"`
    Status      string    `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
