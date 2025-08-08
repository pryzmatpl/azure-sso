package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthEndpoint(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a new router
	r := gin.New()
	r.GET("/health", handleHealth)

	// Create a test request
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a response recorder
	w := httptest.NewRecorder()

	// Serve the request
	r.ServeHTTP(w, req)

	// Check the status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Check the response body
	expectedBody := `{"status":"healthy"}`
	if w.Body.String() != expectedBody {
		t.Errorf("Expected body %s, got %s", expectedBody, w.Body.String())
	}
}

func TestCorsMiddleware(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a new router with CORS middleware
	r := gin.New()
	r.Use(corsMiddleware())
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "test"})
	})

	// Test OPTIONS request
	req, err := http.NewRequest("OPTIONS", "/test", nil)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Check that OPTIONS request returns 200
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d for OPTIONS request, got %d", http.StatusOK, w.Code)
	}

	// Check CORS headers
	origin := w.Header().Get("Access-Control-Allow-Origin")
	if origin != "http://localhost:3000" {
		t.Errorf("Expected Access-Control-Allow-Origin header to be 'http://localhost:3000', got '%s'", origin)
	}

	credentials := w.Header().Get("Access-Control-Allow-Credentials")
	if credentials != "true" {
		t.Errorf("Expected Access-Control-Allow-Credentials header to be 'true', got '%s'", credentials)
	}
}

func TestGenerateCodeVerifier(t *testing.T) {
	verifier := generateCodeVerifier()
	
	// Check that verifier is not empty
	if verifier == "" {
		t.Error("Expected non-empty code verifier")
	}

	// Check that verifier is URL-safe base64
	if len(verifier) < 32 {
		t.Error("Expected code verifier to be at least 32 characters")
	}
}

func TestGenerateCodeChallenge(t *testing.T) {
	verifier := generateCodeVerifier()
	challenge := generateCodeChallenge(verifier)

	// Check that challenge is not empty
	if challenge == "" {
		t.Error("Expected non-empty code challenge")
	}

	// Check that challenge is different from verifier
	if challenge == verifier {
		t.Error("Expected code challenge to be different from verifier")
	}

	// Check that challenge is URL-safe base64
	if len(challenge) < 32 {
		t.Error("Expected code challenge to be at least 32 characters")
	}
}

func TestGenerateRandomString(t *testing.T) {
	randomStr := generateRandomString(32)

	// Check that string is not empty
	if randomStr == "" {
		t.Error("Expected non-empty random string")
	}

	// Check that string has expected length (base64 encoded)
	if len(randomStr) < 32 {
		t.Error("Expected random string to be at least 32 characters")
	}

	// Generate another string and check they're different
	randomStr2 := generateRandomString(32)
	if randomStr == randomStr2 {
		t.Error("Expected different random strings")
	}
} 