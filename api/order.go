package api

import (
	"database/sql"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
)

type OrderRequest struct {
	UserName        string  `json:"user_name"`
	UserPhone       string  `json:"user_phone"`
	ShippingAddress string  `json:"shipping_address"`
	PaymentMethod   string  `json:"payment_method"`
	ProductName     string  `json:"product_name"`
	TotalAmount     float64 `json:"total_amount"`
}

func HandleOrder(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req OrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		orderCode := "INV-2026-" + strconv.Itoa(10000+rand.Intn(90000))

		if db == nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "order_code": orderCode, "message": "Pesanan berhasil dicatat (Mode Lokal)"})
			return
		}

		_, err := db.Exec("INSERT INTO orders (order_code, total_amount, payment_method, shipping_address, status) VALUES ($1, $2, $3, $4, 'Pending')",
			orderCode, req.TotalAmount, req.PaymentMethod, req.ShippingAddress)

		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Gagal menyimpan pesanan ke database: " + err.Error()})
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "order_code": orderCode, "message": "Pesanan berhasil dibuat!"})
	}
}
