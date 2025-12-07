package main

import (
	"context"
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
var kafkaClient *kgo.Client

type OrderItem struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type CreateOrderRequest struct {
	UserID string      `json:"user_id" binding:"required"`
	Items  []OrderItem `json:"items" binding:"required"`
}

type Order struct {
	ID        string      `json:"id"`
	UserID    string      `json:"user_id"`
	Items     []OrderItem `json:"items"`
	Status    string      `json:"status"` // pending, processing, completed, failed
	Total     float64     `json:"total"`
	CreatedAt time.Time   `json:"created_at"`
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

	// Initialize Kafka producer
	seeds := []string{getEnv("KAFKA_BROKERS", "redpanda:9092")}
	kafkaClient, err = kgo.NewClient(
		kgo.SeedBrokers(seeds...),
	)
	if err != nil {
		log.Fatal("Failed to create Kafka client:", err)
	}
	defer kafkaClient.Close()

	router := gin.Default()
	router.POST("/orders", createOrder)
	router.GET("/orders/:id", getOrder)
	router.GET("/orders/user/:user_id", getUserOrders)
	router.GET("/health", healthCheck)

	port := getEnv("PORT", "8080")
	log.Printf("Order service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

func createTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS orders (
		id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'pending',
		total DECIMAL(10,2) NOT NULL,
		created_at TIMESTAMP DEFAULT NOW()
	);
	
	CREATE TABLE IF NOT EXISTS order_items (
		order_id VARCHAR(255) NOT NULL,
		product_id VARCHAR(255) NOT NULL,
		quantity INTEGER NOT NULL,
		price DECIMAL(10,2) NOT NULL,
		PRIMARY KEY (order_id, product_id)
	);
	
	CREATE TABLE IF NOT EXISTS outbox (
		id SERIAL PRIMARY KEY,
		event_type VARCHAR(100) NOT NULL,
		payload JSONB NOT NULL,
		published BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT NOW()
	);
	`
	_, err := db.Exec(query)
	return err
}

func createOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate total
	var total float64
	for _, item := range req.Items {
		total += item.Price * float64(item.Quantity)
	}

	orderID := generateID()
	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	// Create order
	_, err = tx.Exec("INSERT INTO orders (id, user_id, status, total) VALUES ($1, $2, 'pending', $3)",
		orderID, req.UserID, total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create order items
	for _, item := range req.Items {
		_, err = tx.Exec("INSERT INTO order_items (order_id, product_id, quantity, price) VALUES ($1, $2, $3, $4)",
			orderID, item.ProductID, item.Quantity, item.Price)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// Create outbox event (Transactional Outbox pattern)
	eventPayload, _ := json.Marshal(map[string]interface{}{
		"order_id": orderID,
		"user_id":  req.UserID,
		"items":    req.Items,
		"total":    total,
		"timestamp": time.Now().Unix(),
	})

	_, err = tx.Exec("INSERT INTO outbox (event_type, payload) VALUES ($1, $2)",
		"order.created", string(eventPayload))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish event (async)
	go publishOutboxEvents()

	order := Order{
		ID:        orderID,
		UserID:    req.UserID,
		Items:     req.Items,
		Status:    "pending",
		Total:     total,
		CreatedAt: time.Now(),
	}

	c.JSON(http.StatusCreated, order)
}

func publishOutboxEvents() {
	rows, err := db.Query("SELECT id, event_type, payload FROM outbox WHERE published = FALSE ORDER BY id LIMIT 100")
	if err != nil {
		log.Printf("Failed to query outbox: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var eventType, payload string
		if err := rows.Scan(&id, &eventType, &payload); err != nil {
			continue
		}

		// Publish to Kafka
		record := &kgo.Record{
			Topic: "order-events",
			Key:   []byte(eventType),
			Value: []byte(payload),
		}
		kafkaClient.Produce(context.Background(), record, nil)

		// Mark as published
		db.Exec("UPDATE outbox SET published = TRUE WHERE id = $1", id)
	}
}

func getOrder(c *gin.Context) {
	orderID := c.Param("id")

	var order Order
	err := db.QueryRow("SELECT id, user_id, status, total, created_at FROM orders WHERE id = $1", orderID).Scan(
		&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get order items
	rows, err := db.Query("SELECT product_id, quantity, price FROM order_items WHERE order_id = $1", orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var item OrderItem
		rows.Scan(&item.ProductID, &item.Quantity, &item.Price)
		order.Items = append(order.Items, item)
	}

	c.JSON(http.StatusOK, order)
}

func getUserOrders(c *gin.Context) {
	userID := c.Param("user_id")

	rows, err := db.Query("SELECT id, user_id, status, total, created_at FROM orders WHERE user_id = $1 ORDER BY created_at DESC", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var order Order
		rows.Scan(&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt)
		orders = append(orders, order)
	}

	c.JSON(http.StatusOK, orders)
}

func healthCheck(c *gin.Context) {
	if err := db.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

