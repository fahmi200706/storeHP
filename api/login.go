package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func HandleLogin(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			// Fallback login dummy
			json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "role": "customer", "name": "Pelanggan Setia"})
			return
		}

		var name, role string
		err := db.QueryRow("SELECT name, role FROM users WHERE email = $1 AND password_hash = $2", req.Email, req.Password).Scan(&name, &role)
		if err != nil {
			// Cek apakah login sebagai admin default
			if req.Email == "admin@nexphone.com" && req.Password == "admin123" {
				json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "role": "admin", "name": "Admin NexPhone"})
				return
			}
			json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Email atau password salah!"})
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "role": role, "name": name})
	}
}
