package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"toko-hp/admin"
	"toko-hp/api"
	"toko-hp/checkout"
	"toko-hp/home"
	"toko-hp/landing"
	"toko-hp/login"
	"toko-hp/register"
	"toko-hp/tracking"
)

var db *sql.DB

func initDB() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = os.Getenv("NEON_DB_URL")
	}

	if connStr != "" {
		var err error
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			log.Println("Gagal membuka koneksi database:", err)
			return
		}

		if err = db.Ping(); err != nil {
			log.Println("Koneksi ke Neon.tech gagal:", err)
			return
		}
		fmt.Println("Berhasil terhubung ke database PostgreSQL (Neon.tech)! 🚀")
	} else {
		fmt.Println("Info: Berjalan tanpa koneksi database cloud (Mode Statis/Lokal).")
	}
}

func main() {
	initDB()

	// Serve static images folder
	fsImages := http.FileServer(http.Dir("images"))
	http.Handle("/images/", http.StripPrefix("/images/", fsImages))

	// Frontend Pages
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, landing.LandingHTML)
	})

	http.HandleFunc("/profil", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, landing.ProfilHTML)
	})

	http.HandleFunc("/detail", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, landing.DetailHTML)
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, login.LoginHTML)
	})

	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, register.RegisterHTML)
	})

	http.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, home.HomeHTML)
	})

	http.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, admin.AdminHTML)
	})

	http.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, checkout.CheckoutHTML)
	})

	http.HandleFunc("/tracking", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, tracking.TrackingHTML)
	})

	// Backend API Endpoints
	http.HandleFunc("/api/register", api.HandleRegister(db))
	http.HandleFunc("/api/login", api.HandleLogin(db))
	http.HandleFunc("/api/order", api.HandleOrder(db))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server running on port " + port)
	http.ListenAndServe(":"+port, nil)
}
