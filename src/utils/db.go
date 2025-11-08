
package utils

import (
    "database/sql"
    _ "github.com/lib/pq"
    "os"
)

func InitDB() *sql.DB {
    connStr := "host=" + os.Getenv("DB_HOST") +
        " user=" + os.Getenv("DB_USER") +
        " password=" + os.Getenv("DB_PASS") +
        " dbname=" + os.Getenv("DB_NAME") +
        " sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        panic(err)
    }
    return db
}
