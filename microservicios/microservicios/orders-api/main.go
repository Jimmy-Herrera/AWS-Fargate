package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

type Order struct {
	ID        int64  `json:"id"`
	Customer  string `json:"customer"`
	Product   string `json:"product"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

var db *sql.DB

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	o.Status = "pendiente"
	o.CreatedAt = time.Now().Format(time.RFC3339)
	res, err := db.Exec("INSERT INTO orders (customer, product, quantity, status, created_at) VALUES (?, ?, ?, ?, ?)",
		o.Customer, o.Product, o.Quantity, o.Status, o.CreatedAt)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	o.ID, _ = res.LastInsertId()
	writeJSON(w, 201, o)
}

func listOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, customer, product, quantity, status, created_at FROM orders")
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	orders := []Order{}
	for rows.Next() {
		var o Order
		rows.Scan(&o.ID, &o.Customer, &o.Product, &o.Quantity, &o.Status, &o.CreatedAt)
		orders = append(orders, o)
	}
	writeJSON(w, 200, orders)
}

func getOrder(w http.ResponseWriter, r *http.Request) {
	var o Order
	err := db.QueryRow("SELECT id, customer, product, quantity, status, created_at FROM orders WHERE id = ?", r.PathValue("id")).
		Scan(&o.ID, &o.Customer, &o.Product, &o.Quantity, &o.Status, &o.CreatedAt)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	writeJSON(w, 200, o)
}

func updateStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "JSON invalido"})
		return
	}
	res, err := db.Exec("UPDATE orders SET status = ? WHERE id = ?", body.Status, r.PathValue("id"))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, 404, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	getOrder(w, r)
}

func deleteOrder(w http.ResponseWriter, r *http.Request) {
	res, err := db.Exec("DELETE FROM orders WHERE id = ?", r.PathValue("id"))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, 404, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	writeJSON(w, 200, map[string]string{"mensaje": "Pedido eliminado"})
}

func main() {
	var err error

	if os.Getenv("DB_TYPE") == "mysql" {
		name := os.Getenv("DB_NAME")
		cfg := mysql.NewConfig()
		cfg.User = os.Getenv("DB_USER")
		cfg.Passwd = os.Getenv("DB_PASSWORD")
		cfg.Net = "tcp"
		cfg.Addr = os.Getenv("DB_HOST") + ":3306"
		cfg.ClientFoundRows = true

		var first *sql.DB
		first, err = sql.Open("mysql", cfg.FormatDSN())
		if err != nil {
			panic(err)
		}
		_, err = first.Exec("CREATE DATABASE IF NOT EXISTS " + name)
		if err != nil {
			panic(err)
		}
		first.Close()

		cfg.DBName = name
		db, err = sql.Open("mysql", cfg.FormatDSN())
		if err != nil {
			panic(err)
		}
		_, err = db.Exec("CREATE TABLE IF NOT EXISTS orders (id INT AUTO_INCREMENT PRIMARY KEY, customer VARCHAR(100) NOT NULL, product VARCHAR(100) NOT NULL, quantity INT NOT NULL, status VARCHAR(50) NOT NULL, created_at VARCHAR(50) NOT NULL)")
		if err != nil {
			panic(err)
		}
	} else {
		path := os.Getenv("DB_PATH")
		if path == "" {
			path = "/data/orders.db"
		}
		os.MkdirAll(filepath.Dir(path), 0755)

		db, err = sql.Open("sqlite", path)
		if err != nil {
			panic(err)
		}
		_, err = db.Exec("CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY AUTOINCREMENT, customer TEXT NOT NULL, product TEXT NOT NULL, quantity INTEGER NOT NULL, status TEXT NOT NULL, created_at TEXT NOT NULL)")
		if err != nil {
			panic(err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", createOrder)
	mux.HandleFunc("GET /orders", listOrders)
	mux.HandleFunc("GET /orders/{id}", getOrder)
	mux.HandleFunc("PUT /orders/{id}", updateStatus)
	mux.HandleFunc("DELETE /orders/{id}", deleteOrder)

	http.ListenAndServe(":8002", mux)
}