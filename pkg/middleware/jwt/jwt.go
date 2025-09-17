package jwtmiddleware

import (
	"fmt"
	"time"

	"go_template_v3/pkg/middleware/helper"
	loginmodel "go_template_v3/pkg/services/loginSystem/model"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v4"
)

var jwtSecret []byte
var jwtExpiry time.Duration

// Setup initializes the secret and expiry (called once in main.go)
func Setup(secret string, expiryHours int) {
	jwtSecret = []byte(secret)
	jwtExpiry = time.Duration(expiryHours) * time.Minute
}

// GenerateToken creates a JWT for a given user
func GenerateToken(user *loginmodel.User) (string, error) {

	claims := jwt.MapClaims{
		"user_id":          user.ID,
		"username":         user.Username,
		"email":            user.Email,
		"institution_code": user.InstitutionCode,
		"exp":              time.Now().Add(jwtExpiry).Unix(),
		"iat":              time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// GenerateRefreshToken creates a long-lived refresh token
func GenerateRefreshToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 days
		"iat":     time.Now().Unix(),
		"type":    "refresh", // ✅ to distinguish from access token
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// JWTMiddleware is a function of type func(*fiber.Ctx) error
func JWTMiddleware(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	fmt.Println("[JWT DEBUG] Authorization header:", authHeader)

	if authHeader == "" {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "missing Authorization header")
	}

	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		authHeader = authHeader[7:]
	} else {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid token format"})
	}
	fmt.Println("[JWT DEBUG] Token string:", authHeader)

	claims, err := ParseToken(authHeader)
	if err != nil {
		fmt.Println("[JWT DEBUG] ParseToken error:", err)
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, fmt.Sprintf("invalid token: %v", err))
	}
	fmt.Printf("[JWT DEBUG] Parsed claims: %#v\n", claims)

	if claims == nil {
		fmt.Println("[JWT DEBUG] Claims is nil, cannot inject")
		return c.Status(401).JSON(fiber.Map{"error": "Invalid token claims"})
	}

	if expRaw, ok := claims["exp"].(float64); ok {
		exp := time.Unix(int64(expRaw), 0)
		if time.Now().After(exp) {
			fmt.Println("[JWT DEBUG] Token expired at", exp)
			return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "token expired")
		}
	}

	storedUser := c.Locals("user", claims)
	fmt.Printf("[JWT DEBUG] c.Locals(\"user\") after injection: %#v\n", storedUser)

	return c.Next()
}

// ParseToken (works for both access & refresh)
func ParseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}
