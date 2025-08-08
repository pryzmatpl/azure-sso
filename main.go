package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lestrrat-go/jwx/v2/jwk"
	azurejwt "github.com/lestrrat-go/jwx/v2/jwt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/microsoft"
)

var (
	oauthConfig = &oauth2.Config{
		ClientID:     os.Getenv("AZURE_CLIENT_ID"),
		ClientSecret: os.Getenv("AZURE_CLIENT_SECRET"),
		RedirectURL:  "http://localhost:8080/callback",
		Scopes:       []string{"User.Read", "openid", "profile", "email"},
		Endpoint:     microsoft.AzureADEndpoint(os.Getenv("AZURE_TENANT_ID")),
	}
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
)

type UserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type PKCEState struct {
	CodeVerifier string `json:"code_verifier"`
	State        string `json:"state"`
}

func main() {
	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/login", handleLogin)
	r.GET("/callback", handleCallback)
	r.POST("/validate", handleValidate)
	r.GET("/logout", handleLogout)
	r.GET("/health", handleHealth)

	log.Printf("Starting Azure SSO Gateway on port 8080")
	log.Fatal(r.Run(":8080"))
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	}
}

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func handleLogin(c *gin.Context) {
	// Generate PKCE code verifier and challenge
	codeVerifier := generateCodeVerifier()
	codeChallenge := generateCodeChallenge(codeVerifier)
	state := generateRandomString(32)

	// Store PKCE state (in production, use Redis or similar)
	_ = PKCEState{
		CodeVerifier: codeVerifier,
		State:        state,
	}
	
	// In production, store this in Redis with expiration
	// For demo, we'll pass it as a parameter (not secure for production)
	stateParam := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s|%s", codeVerifier, state)))

	authURL := oauthConfig.AuthCodeURL(state, 
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("response_mode", "query"),
		oauth2.SetAuthURLParam("response_type", "code"),
		oauth2.SetAuthURLParam("state", stateParam),
	)

	c.Redirect(http.StatusTemporaryRedirect, authURL)
}

func handleCallback(c *gin.Context) {
	code := c.Query("code")
	stateParam := c.Query("state")
	
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing authorization code"})
		return
	}

	if stateParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing state parameter"})
		return
	}

	// Decode state parameter to get code verifier
	stateBytes, err := base64.StdEncoding.DecodeString(stateParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state parameter"})
		return
	}

	stateParts := strings.Split(string(stateBytes), "|")
	if len(stateParts) != 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state format"})
		return
	}

	codeVerifier := stateParts[0]
	_ = stateParts[1]

	// Exchange authorization code for tokens with PKCE
	token, err := oauthConfig.Exchange(context.Background(), code, 
		oauth2.SetAuthURLParam("code_verifier", codeVerifier),
	)
	if err != nil {
		log.Printf("Token exchange failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token exchange failed"})
		return
	}

	// Get ID token
	idToken, ok := token.Extra("id_token").(string)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing id_token"})
		return
	}

	// Validate Azure AD ID token
	userInfo, err := validateAzureToken(idToken)
	if err != nil {
		log.Printf("Token validation failed: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid id_token"})
		return
	}

	// Issue session JWT
	sessionClaims := jwt.MapClaims{
		"sub":   userInfo.ID,
		"email": userInfo.Email,
		"name":  userInfo.Name,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(time.Hour).Unix(),
		"iss":   "azursso-gateway",
		"aud":   "azursso-frontend",
	}

	sessionToken := jwt.NewWithClaims(jwt.SigningMethodHS256, sessionClaims)
	signedToken, err := sessionToken.SignedString(jwtSecret)
	if err != nil {
		log.Printf("Failed to sign JWT: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create session"})
		return
	}

	// Set secure cookie
	c.SetCookie("azursso_session", signedToken, 3600, "/", "", false, true)
	
	// Redirect to frontend
	c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000")
}

func handleValidate(c *gin.Context) {
	sessionCookie, err := c.Cookie("azursso_session")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing session token"})
		return
	}

	token, err := jwt.Parse(sessionCookie, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session token"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
		return
	}

	// Check if token is expired
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "session expired"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":    claims["sub"],
			"email": claims["email"],
			"name":  claims["name"],
		},
		"expires_at": claims["exp"],
	})
}

func handleLogout(c *gin.Context) {
	// Clear session cookie
	c.SetCookie("azursso_session", "", -1, "/", "", false, true)
	
	// Redirect to Azure AD logout
	logoutURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/logout?post_logout_redirect_uri=http://localhost:3000", 
		os.Getenv("AZURE_TENANT_ID"))
	c.Redirect(http.StatusTemporaryRedirect, logoutURL)
}

func validateAzureToken(idToken string) (*UserInfo, error) {
	// Fetch JWKS from Azure AD
	jwksURL := fmt.Sprintf("https://login.microsoftonline.com/%s/discovery/v2.0/keys", 
		os.Getenv("AZURE_TENANT_ID"))
	
	set, err := jwk.Fetch(context.Background(), jwksURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %v", err)
	}

	// Parse and validate the token
	token, err := azurejwt.Parse([]byte(idToken), azurejwt.WithKeySet(set), azurejwt.WithValidate(true))
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %v", err)
	}

	// Validate issuer
	issuer, _ := token.Get("iss")
	expectedIssuer := fmt.Sprintf("https://login.microsoftonline.com/%s/v2.0", os.Getenv("AZURE_TENANT_ID"))
	if issuer != expectedIssuer {
		return nil, fmt.Errorf("invalid issuer: %s", issuer)
	}

	// Validate audience
	audience, _ := token.Get("aud")
	if audience != os.Getenv("AZURE_CLIENT_ID") {
		return nil, fmt.Errorf("invalid audience: %s", audience)
	}

	// Extract user information
	userInfo := &UserInfo{}
	
	if sub, _ := token.Get("sub"); sub != nil {
		userInfo.ID = sub.(string)
	}
	
	if email, _ := token.Get("email"); email != nil {
		userInfo.Email = email.(string)
	}
	
	if name, _ := token.Get("name"); name != nil {
		userInfo.Name = name.(string)
	}

	return userInfo, nil
}

func generateCodeVerifier() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func generateCodeChallenge(codeVerifier string) string {
	h := sha256.New()
	h.Write([]byte(codeVerifier))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func generateRandomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
} 