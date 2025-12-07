package main

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

var (
	authServiceURL = getEnv("AUTH_SERVICE_URL", "http://auth-service:8080")
	redisClient    *redis.Client
	limiter        = rate.NewLimiter(rate.Every(time.Second), 100) // 100 req/sec
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func main() {
	// Initialize Redis for rate limiting
	redisClient = redis.NewClient(&redis.Options{
		Addr: getEnv("REDIS_URL", "redis:6379"),
	})

	router := gin.Default()

	// Health check
	router.GET("/health", healthCheck)

	// Public routes
	router.POST("/api/auth/register", proxyToAuth)
	router.POST("/api/auth/login", proxyToAuth)

	// Protected routes
	api := router.Group("/api")
	api.Use(authMiddleware, rateLimitMiddleware)
	{
		api.Any("/products/*path", proxyToService("http://product-service:8080"))
		api.Any("/cart/*path", proxyToService("http://cart-service:8080"))
		api.Any("/orders/*path", proxyToService("http://order-service:8080"))
		api.Any("/pricing/*path", proxyToService("http://pricing-service:8080"))
		api.Any("/recommendations/*path", proxyToService("http://recommendation-service:8080"))
	}

	port := getEnv("PORT", "8000")
	log.Printf("API Gateway running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func authMiddleware(c *gin.Context) {
	tokenString := extractToken(c)
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		c.Abort()
		return
	}

	// Validate JWT (simplified - in production, fetch public key from auth-service)
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// In production, fetch public key from auth-service
		return []byte(getEnv("JWT_SECRET", "your-secret-key")), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		c.Abort()
		return
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
		c.Abort()
		return
	}

	c.Set("user_id", claims.UserID)
	c.Set("email", claims.Email)
	c.Next()
}

func rateLimitMiddleware(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		userID = c.ClientIP()
	}

	key := fmt.Sprintf("ratelimit:%s", userID)
	ctx := context.Background()

	// Check rate limit in Redis
	count, err := redisClient.Incr(ctx, key).Result()
	if err == nil {
		if count == 1 {
			redisClient.Expire(ctx, key, time.Minute)
		}
		if count > 100 { // 100 requests per minute
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			c.Abort()
			return
		}
	}

	c.Next()
}

func proxyToAuth(c *gin.Context) {
	proxyRequest(c, authServiceURL)
}

func proxyToService(baseURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		proxyRequest(c, baseURL)
	}
}

func proxyRequest(c *gin.Context, targetURL string) {
	path := c.Param("path")
	if path == "" {
		path = c.Request.URL.Path
	}

	url := targetURL + path
	if c.Request.URL.RawQuery != "" {
		url += "?" + c.Request.URL.RawQuery
	}

	req, err := http.NewRequest(c.Request.Method, url, c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Copy headers
	for k, v := range c.Request.Header {
		req.Header[k] = v
	}

	// Add user context
	if userID, exists := c.Get("user_id"); exists {
		req.Header.Set("X-User-ID", fmt.Sprintf("%v", userID))
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}

func extractToken(c *gin.Context) string {
	bearer := c.GetHeader("Authorization")
	if bearer == "" {
		return ""
	}
	parts := strings.Split(bearer, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}
	return parts[1]
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

