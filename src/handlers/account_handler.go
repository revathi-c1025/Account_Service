
package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"
    "account-service/src/models"
    "account-service/src/services"
    "database/sql"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestCount = prometheus.NewCounter(prometheus.CounterOpts{
    Name: "account_requests_total",
    Help: "Total number of requests to account service",
})

func init() {
    prometheus.MustRegister(requestCount)
}

func SetupRoutes(db *sql.DB) http.Handler {
    mux := http.NewServeMux()
    mux.Handle("/metrics", promhttp.Handler())
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    mux.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
        requestCount.Inc()
        switch r.Method {
        case http.MethodPost:
            var acc models.Account
            json.NewDecoder(r.Body).Decode(&acc)
            err := services.CreateAccount(db, acc)
            if err != nil {
                http.Error(w, "Failed to create account", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
        case http.MethodPut:
            var acc models.Account
            json.NewDecoder(r.Body).Decode(&acc)
            err := services.UpdateAccountStatus(db, acc.ID, acc.Status)
            if err != nil {
                http.Error(w, "Failed to update account", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusOK)
        case http.MethodDelete:
            idStr := r.URL.Query().Get("id")
            id, err := strconv.Atoi(idStr)
            if err != nil {
                http.Error(w, "Invalid account ID", http.StatusBadRequest)
                return
            }
            err = services.CloseAccount(db, id)
            if err != nil {
                http.Error(w, "Failed to close account", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusOK)
        }
    })

    mux.HandleFunc("/accounts/balance", func(w http.ResponseWriter, r *http.Request) {
        idStr := r.URL.Query().Get("id")
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "Invalid account ID", http.StatusBadRequest)
            return
        }
        balance, err := services.GetAccountBalance(db, id)
        if err != nil {
            http.Error(w, "Failed to fetch balance", http.StatusInternalServerError)
            return
        }
        json.NewEncoder(w).Encode(map[string]float64{"balance": balance})
    })

    return mux
}
