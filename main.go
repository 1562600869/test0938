package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Batch struct {
	ID             int64   `json:"id"`
	Origin         string  `json:"origin"`
	Specification  string  `json:"specification"`
	Quality        string  `json:"quality"`
	PurchaseDate   string  `json:"purchaseDate"`
	Quantity       float64 `json:"quantity"`
	PurchasePrice  int64   `json:"purchasePrice"`
}

type Sale struct {
	ID           int64   `json:"id"`
	BatchID      int64   `json:"batchId"`
	SaleDate     string  `json:"saleDate"`
	Quantity     float64 `json:"quantity"`
	SalePrice    int64   `json:"salePrice"`
}

type Inventory struct {
	BatchID       int64   `json:"batchId"`
	Origin        string  `json:"origin"`
	Specification string  `json:"specification"`
	Quality       string  `json:"quality"`
	TotalQuantity float64 `json:"totalQuantity"`
	SoldQuantity  float64 `json:"soldQuantity"`
	Remaining     float64 `json:"remaining"`
	PurchasePrice int64   `json:"purchasePrice"`
}

type Profit struct {
	BatchID       int64   `json:"batchId"`
	Origin        string  `json:"origin"`
	Specification string  `json:"specification"`
	Quality       string  `json:"quality"`
	TotalCost     int64   `json:"totalCost"`
	TotalRevenue  int64   `json:"totalRevenue"`
	Profit        int64   `json:"profit"`
	SoldQuantity  float64 `json:"soldQuantity"`
}

type PriceTrend struct {
	ID            int64  `json:"id"`
	PurchaseDate  string `json:"purchaseDate"`
	PurchasePrice int64  `json:"purchasePrice"`
}

var db *sql.DB

var validOrigins = map[string]bool{
	"青海": true,
	"西藏": true,
	"四川": true,
	"云南": true,
}

var validSpecifications = map[string]bool{
	"1800条/克": true,
	"2000条/克": true,
	"其他":     true,
}

var validQualities = map[string]bool{
	"特级": true,
	"一级": true,
	"二级": true,
	"统货": true,
}

func validateOrigin(origin string) error {
	if !validOrigins[origin] {
		return fmt.Errorf("产地必须是：青海、西藏、四川、云南")
	}
	return nil
}

func validateSpecification(spec string) error {
	if !validSpecifications[spec] {
		return fmt.Errorf("规格必须是：1800条/克、2000条/克、其他")
	}
	return nil
}

func validateQuality(quality string) error {
	if !validQualities[quality] {
		return fmt.Errorf("品质等级必须是：特级、一级、二级、统货")
	}
	return nil
}

func validatePositiveInt(price int64, fieldName string) error {
	if price <= 0 {
		return fmt.Errorf("%s必须是正整数", fieldName)
	}
	return nil
}

func validateBatch(b *Batch) error {
	if err := validateOrigin(b.Origin); err != nil {
		return err
	}
	if err := validateSpecification(b.Specification); err != nil {
		return err
	}
	if err := validateQuality(b.Quality); err != nil {
		return err
	}
	if err := validatePositiveInt(b.PurchasePrice, "购入单价"); err != nil {
		return err
	}
	if b.Quantity <= 0 {
		return fmt.Errorf("数量必须大于0")
	}
	if b.PurchaseDate == "" {
		return fmt.Errorf("购入日期不能为空")
	}
	return nil
}

func getRemaining(batchID int64) (float64, error) {
	var remaining float64
	err := db.QueryRow(`
		SELECT b.quantity - COALESCE(SUM(s.quantity), 0)
		FROM batches b
		LEFT JOIN sales s ON b.id = s.batch_id
		WHERE b.id = ?
		GROUP BY b.id
	`, batchID).Scan(&remaining)
	return remaining, err
}

func main() {
	port := flag.Int("port", 6700, "server port")
	flag.Parse()

	var err error
	db, err = sql.Open("sqlite3", "./cordyceps.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/api/batches", handleBatches)
	http.HandleFunc("/api/batches/", handleBatch)
	http.HandleFunc("/api/sales", handleSales)
	http.HandleFunc("/api/sales/", handleSale)
	http.HandleFunc("/api/inventory", handleInventory)
	http.HandleFunc("/api/profit", handleProfit)
	http.HandleFunc("/api/prices", handlePrices)

	log.Printf("Server starting on port %d...", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}

func initDB() {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS batches (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		origin TEXT NOT NULL,
		specification TEXT NOT NULL,
		quality TEXT NOT NULL,
		purchase_date TEXT NOT NULL,
		quantity REAL NOT NULL,
		purchase_price INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS sales (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		batch_id INTEGER NOT NULL,
		sale_date TEXT NOT NULL,
		quantity REAL NOT NULL,
		sale_price INTEGER NOT NULL,
		FOREIGN KEY (batch_id) REFERENCES batches(id)
	);
	`
	_, err := db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	if _, err := os.Stat("./static"); os.IsNotExist(err) {
		os.Mkdir("./static", 0755)
	}
}

func handleBatches(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {
	case "GET":
		rows, err := db.Query("SELECT id, origin, specification, quality, purchase_date, quantity, purchase_price FROM batches ORDER BY purchase_date DESC, id DESC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var batches []Batch
		for rows.Next() {
			var b Batch
			err := rows.Scan(&b.ID, &b.Origin, &b.Specification, &b.Quality, &b.PurchaseDate, &b.Quantity, &b.PurchasePrice)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			batches = append(batches, b)
		}
		json.NewEncoder(w).Encode(batches)

	case "POST":
		var b Batch
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := validateBatch(&b); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		result, err := db.Exec(`
			INSERT INTO batches (origin, specification, quality, purchase_date, quantity, purchase_price)
			VALUES (?, ?, ?, ?, ?, ?)
		`, b.Origin, b.Specification, b.Quality, b.PurchaseDate, b.Quantity, b.PurchasePrice)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		b.ID, _ = result.LastInsertId()
		json.NewEncoder(w).Encode(b)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleBatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	idStr := filepath.Base(r.URL.Path)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid batch ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "GET":
		var b Batch
		err := db.QueryRow("SELECT id, origin, specification, quality, purchase_date, quantity, purchase_price FROM batches WHERE id = ?", id).
			Scan(&b.ID, &b.Origin, &b.Specification, &b.Quality, &b.PurchaseDate, &b.Quantity, &b.PurchasePrice)
		if err == sql.ErrNoRows {
			http.Error(w, "Batch not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(b)

	case "PUT":
		var b Batch
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := validateBatch(&b); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		_, err := db.Exec(`
			UPDATE batches SET origin = ?, specification = ?, quality = ?, purchase_date = ?, quantity = ?, purchase_price = ?
			WHERE id = ?
		`, b.Origin, b.Specification, b.Quality, b.PurchaseDate, b.Quantity, b.PurchasePrice, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		b.ID = id
		json.NewEncoder(w).Encode(b)

	case "DELETE":
		tx, err := db.Begin()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("DELETE FROM sales WHERE batch_id = ?", id)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("DELETE FROM batches WHERE id = ?", id)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tx.Commit()
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleSales(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {
	case "GET":
		rows, err := db.Query(`
			SELECT s.id, s.batch_id, s.sale_date, s.quantity, s.sale_price,
			       b.origin, b.specification, b.quality
			FROM sales s
			JOIN batches b ON s.batch_id = b.id
			ORDER BY s.sale_date DESC, s.id DESC
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var sales []map[string]interface{}
		for rows.Next() {
			var s Sale
			var origin, spec, quality string
			err := rows.Scan(&s.ID, &s.BatchID, &s.SaleDate, &s.Quantity, &s.SalePrice, &origin, &spec, &quality)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			sales = append(sales, map[string]interface{}{
				"id":            s.ID,
				"batchId":       s.BatchID,
				"saleDate":      s.SaleDate,
				"quantity":      s.Quantity,
				"salePrice":     s.SalePrice,
				"batchOrigin":   origin,
				"batchSpec":     spec,
				"batchQuality":  quality,
			})
		}
		json.NewEncoder(w).Encode(sales)

	case "POST":
		var s Sale
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := validatePositiveInt(s.SalePrice, "出售单价"); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if s.Quantity <= 0 {
			http.Error(w, "出售克数必须大于0", http.StatusBadRequest)
			return
		}
		if s.BatchID <= 0 {
			http.Error(w, "请选择有效的批次", http.StatusBadRequest)
			return
		}

		if s.SaleDate == "" {
			s.SaleDate = time.Now().Format("2006-01-02")
		}

		remaining, err := getRemaining(s.BatchID)
		if err != nil {
			http.Error(w, "批次不存在", http.StatusBadRequest)
			return
		}

		if remaining < s.Quantity {
			http.Error(w, fmt.Sprintf("库存不足，剩余 %.2f 克", remaining), http.StatusBadRequest)
			return
		}

		result, err := db.Exec(`
			INSERT INTO sales (batch_id, sale_date, quantity, sale_price)
			VALUES (?, ?, ?, ?)
		`, s.BatchID, s.SaleDate, s.Quantity, s.SalePrice)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		s.ID, _ = result.LastInsertId()
		json.NewEncoder(w).Encode(s)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleSale(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	idStr := filepath.Base(r.URL.Path)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid sale ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "GET":
		var s Sale
		err := db.QueryRow("SELECT id, batch_id, sale_date, quantity, sale_price FROM sales WHERE id = ?", id).
			Scan(&s.ID, &s.BatchID, &s.SaleDate, &s.Quantity, &s.SalePrice)
		if err == sql.ErrNoRows {
			http.Error(w, "Sale not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(s)

	case "PUT":
		var s Sale
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := validatePositiveInt(s.SalePrice, "出售单价"); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if s.Quantity <= 0 {
			http.Error(w, "出售克数必须大于0", http.StatusBadRequest)
			return
		}
		if s.BatchID <= 0 {
			http.Error(w, "请选择有效的批次", http.StatusBadRequest)
			return
		}

		var oldSale Sale
		err = db.QueryRow("SELECT batch_id, quantity FROM sales WHERE id = ?", id).
			Scan(&oldSale.BatchID, &oldSale.Quantity)
		if err == sql.ErrNoRows {
			http.Error(w, "出售记录不存在", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		remaining, err := getRemaining(s.BatchID)
		if err != nil {
			http.Error(w, "批次不存在", http.StatusBadRequest)
			return
		}

		available := remaining
		if s.BatchID == oldSale.BatchID {
			available = remaining + oldSale.Quantity
		}

		if available < s.Quantity {
			http.Error(w, fmt.Sprintf("库存不足，剩余 %.2f 克", available), http.StatusBadRequest)
			return
		}

		_, err = db.Exec(`
			UPDATE sales SET batch_id = ?, sale_date = ?, quantity = ?, sale_price = ?
			WHERE id = ?
		`, s.BatchID, s.SaleDate, s.Quantity, s.SalePrice, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.ID = id
		json.NewEncoder(w).Encode(s)

	case "DELETE":
		_, err := db.Exec("DELETE FROM sales WHERE id = ?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleInventory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query(`
		SELECT b.id, b.origin, b.specification, b.quality, b.quantity,
		       COALESCE(SUM(s.quantity), 0) as sold_quantity,
		       b.quantity - COALESCE(SUM(s.quantity), 0) as remaining,
		       b.purchase_price
		FROM batches b
		LEFT JOIN sales s ON b.id = s.batch_id
		GROUP BY b.id
		HAVING remaining > 0
		ORDER BY b.purchase_date DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var inventory []Inventory
	for rows.Next() {
		var inv Inventory
		err := rows.Scan(&inv.BatchID, &inv.Origin, &inv.Specification, &inv.Quality,
			&inv.TotalQuantity, &inv.SoldQuantity, &inv.Remaining, &inv.PurchasePrice)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		inventory = append(inventory, inv)
	}
	json.NewEncoder(w).Encode(inventory)
}

func handleProfit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query(`
		SELECT b.id, b.origin, b.specification, b.quality,
		       COALESCE(SUM(s.quantity), 0) as sold_quantity,
		       b.purchase_price * COALESCE(SUM(s.quantity), 0) as total_cost,
		       COALESCE(SUM(s.quantity * s.sale_price), 0) as total_revenue,
		       COALESCE(SUM(s.quantity * s.sale_price), 0) - (b.purchase_price * COALESCE(SUM(s.quantity), 0)) as profit
		FROM batches b
		LEFT JOIN sales s ON b.id = s.batch_id
		GROUP BY b.id
		HAVING sold_quantity > 0
		ORDER BY profit DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var profits []Profit
	for rows.Next() {
		var p Profit
		err := rows.Scan(&p.BatchID, &p.Origin, &p.Specification, &p.Quality,
			&p.SoldQuantity, &p.TotalCost, &p.TotalRevenue, &p.Profit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		profits = append(profits, p)
	}
	json.NewEncoder(w).Encode(profits)
}

func handlePrices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query(`
		SELECT id, purchase_date, purchase_price
		FROM (
			SELECT id, purchase_date, purchase_price
			FROM batches
			ORDER BY purchase_date DESC, id DESC
			LIMIT 10
		) sub
		ORDER BY purchase_date ASC, id ASC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var prices []PriceTrend
	for rows.Next() {
		var pt PriceTrend
		err := rows.Scan(&pt.ID, &pt.PurchaseDate, &pt.PurchasePrice)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		prices = append(prices, pt)
	}
	json.NewEncoder(w).Encode(prices)
}
