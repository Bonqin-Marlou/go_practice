package hndlrLoginSystem

import (
	"go_template_v3/pkg/middleware/helper"
	jwtmiddleware "go_template_v3/pkg/middleware/jwt"
	ctrLoginSystem "go_template_v3/pkg/services/loginSystem/controller"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v4"
)

type AuthHandler struct {
	AuthService *ctrLoginSystem.AuthService
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	type LoginRequest struct {
		UserIdentity    string `json:"user_identity"`
		Password        string `json:"password"`
		InstitutionCode string `json:"institution_code"`
	}

	var req LoginRequest

	if err := c.Bind().Body(&req); err != nil {
		return helper.JSONResponse(c.Status(400), respcode.ERR_CODE_400, "invalid request")
	}

	if req.UserIdentity == "" || req.Password == "" {
		return helper.JSONResponse(c.Status(400), respcode.ERR_CODE_400, "user_identity and password are required")
	}

	// ✅ AuthService now returns *AuthResult
	authResult, err := h.AuthService.Login(req.UserIdentity, req.Password, req.InstitutionCode)
	if err != nil {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, err.Error())
	}

	return helper.JSONResponseWithData(c.Status(201), respcode.SUC_CODE_201, respcode.SUC_CODE_201_MSG, authResult)
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	// Extract claims injected by JWT middleware
	claims, ok := c.Locals("user").(jwt.MapClaims)
	if !ok {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "invalid token")
	}

	// Get the raw JWT token string
	token := c.Get("Authorization")
	if token == "" {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "missing token")
	}

	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.Bind().Body(&body)
	print("refresh token: " + body.RefreshToken)
	result, err := h.AuthService.Logout(claims, body.RefreshToken)

	if err != nil {
		return helper.JSONResponseWithError(c.Status(500), respcode.ERR_CODE_500, "logout failed", err)
	}

	return helper.JSONResponseWithData(c.Status(200), respcode.SUC_CODE_200, "logged out successfully", result)
}

func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	type RefreshRequest struct {
		RefreshToken string `json:"refresh_token"`
	}

	var req RefreshRequest
	if err := c.Bind().Body(&req); err != nil {
		return helper.JSONResponse(c.Status(400), respcode.ERR_CODE_400, "invalid request")
	}

	claims, err := jwtmiddleware.ParseToken(req.RefreshToken)
	if err != nil {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "invalid refresh token")
	}

	// check DB if refresh token is revoked
	valid, err := h.AuthService.UserRepo.IsRefreshTokenValid(req.RefreshToken)
	if err != nil {
		return helper.JSONResponse(c.Status(500), respcode.ERR_CODE_500, "error checking refresh token")
	}
	if !valid {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "refresh token revoked or expired")
	}

	// ensure it's a refresh token
	if claims["type"] != "refresh" {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "invalid token type")
	}

	// generate new access token
	userID := uint(claims["user_id"].(float64))
	user, err := h.AuthService.UserRepo.FindByID(userID)
	if err != nil {
		return helper.JSONResponse(c.Status(404), respcode.ERR_CODE_404, "user not found")
	}

	newAccessToken, _ := jwtmiddleware.GenerateToken(user)

	return helper.JSONResponseWithData(c.Status(200), respcode.SUC_CODE_200, "new access token issued", fiber.Map{
		"access_token": newAccessToken,
	})
}
