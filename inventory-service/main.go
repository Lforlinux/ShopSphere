package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/twmb/franz-go/pkg/kgo"
)

var db *sql.DB

type InventoryItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type Reservation struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	ProductID string    `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Status    string    `json:"status"` // reserved, confirmed, released
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	var err error
	db, err = sql.Open("postgres", getEnv("DATABASE_URL", "postgres://user:password@postgres:5432/shopsphere?sslmode=disable"))
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := createTables(); err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	// Initialize Kafka consumer for events
	go startEventConsumer()

	router := gin.Default()
	router.GET("/inventory/:product_id", getInventory)
	router.POST("/inventory/reserve", reserveInventory)
	router.POST("/inventory/release", releaseInventory)
	router.GET("/health", healthCheck)

	port := getEnv("PORT", "8080")
	log.Printf("Inventory service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

func createTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS inventory (
		product_id VARCHAR(255) PRIMARY KEY,
		quantity INTEGER NOT NULL DEFAULT 0,
		reserved INTEGER NOT NULL DEFAULT 0,
		updated_at TIMESTAMP DEFAULT NOW()
	);
	
	CREATE TABLE IF NOT EXISTS reservations (
		id VARCHAR(255) PRIMARY KEY,
		order_id VARCHAR(255) NOT NULL,
		product_id VARCHAR(255) NOT NULL,
		quantity INTEGER NOT NULL,
		status VARCHAR(50) NOT NULL,
		created_at TIMESTAMP DEFAULT NOW()
	);
	`
	_, err := db.Exec(query)
	return err
}

func getInventory(c *gin.Context) {
	productID := c.Param("product_id")
	
	var quantity, reserved int
	err := db.QueryRow("SELECT quantity, reserved FROM inventory WHERE product_id = $1", productID).Scan(&quantity, &reserved)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"product_id": productID,
		"available":  quantity - reserved,
		"reserved":   reserved,
		"total":      quantity,
	})
}

func reserveInventory(c *gin.Context) {
	var req struct {
		OrderID   string          `json:"order_id" binding:"required"`
		Items     []InventoryItem `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check availability and reserve
	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	for _, item := range req.Items {
		var available int
		err := tx.QueryRow("SELECT quantity - reserved FROM inventory WHERE product_id = $1", item.ProductID).Scan(&available)
		if err == sql.ErrNoRows {
			tx.Rollback()
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found: " + item.ProductID})
			return
		}
		if available < item.Quantity {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient inventory for product: " + item.ProductID})
			return
		}

		_, err = tx.Exec("UPDATE inventory SET reserved = reserved + $1 WHERE product_id = $2",
			item.Quantity, item.ProductID)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = tx.Exec("INSERT INTO reservations (id, order_id, product_id, quantity, status) VALUES ($1, $2, $3, $4, 'reserved')",
			req.OrderID+"-"+item.ProductID, req.OrderID, item.ProductID, item.Quantity)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "reserved", "order_id": req.OrderID})
}

func releaseInventory(c *gin.Context) {
	var req struct {
		OrderID string `json:"order_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Release reservations
	_, err := db.Exec("UPDATE reservations SET status = 'released' WHERE order_id = $1", req.OrderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update inventory
	_, err = db.Exec(`
		UPDATE inventory 
		SET reserved = reserved - r.quantity 
		FROM reservations r 
		WHERE inventory.product_id = r.product_id AND r.order_id = $1
	`, req.OrderID)

	c.JSON(http.StatusOK, gin.H{"status": "released", "order_id": req.OrderID})
}

func startEventConsumer() {
	// Kafka consumer for order events
	seeds := []string{getEnv("KAFKA_BROKERS", "redpanda:9092")}
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(seeds...),
		kgo.ConsumeTopics("order-events"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		log.Printf("Failed to create Kafka client: %v", err)
		return
	}
	defer cl.Close()

	for {
		fetches := cl.PollFetches(nil)
		fetches.EachRecord(func(r *kgo.Record) {
			// Handle order events (e.g., order failed -> release inventory)
			log.Printf("Received event: %s", string(r.Value))
		})
	}
}

func healthCheck(c *gin.Context) {
	if err := db.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

