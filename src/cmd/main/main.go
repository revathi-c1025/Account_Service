
package main

import (
    "log"
    "net/http"
    "os"

    "account-service/src/handlers"
    "account-service/src/utils"
)

func main() {
    utils.InitLogger()
    db := utils.InitDB()
    defer db.Close()

    router := handlers.SetupRoutes(db)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("Account Service running on port %s", port)
    log.Fatal(http.ListenAndServe(":" + port, router))
}
