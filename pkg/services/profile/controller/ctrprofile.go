package ctrprofile

import (
	"go_template_v3/pkg/middleware/helper"
	"go_template_v3/pkg/services/loginSystem/repository"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v4"
)

type ProfileController struct {
	UserRepo *repository.UserRepository
}

func (pc *ProfileController) GetProfile(c fiber.Ctx) error {
	// Recover from panic to avoid socket hang up
	defer func() {
		if r := recover(); r != nil {
			_ = helper.JSONResponse(c.Status(500), respcode.ERR_CODE_500, "internal server error")
		}
	}()

	// Extract claims from JWT
	claims, ok := c.Locals("user").(jwt.MapClaims)
	if !ok {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "invalid token claims")
	}

	// Get user_id from claims
	userIDFloat, ok := claims["user_id"].(float64) // JWT stores numbers as float64
	if !ok {
		return helper.JSONResponse(c.Status(401), respcode.ERR_CODE_401, "user_id missing in token")
	}
	userID := uint(userIDFloat)

	// Fetch fresh user data from DB
	user, err := pc.UserRepo.FindByID(userID)
	if err != nil {
		return helper.JSONResponse(c.Status(404), respcode.ERR_CODE_404, "user not found")
	}

	// Return user data
	return helper.JSONResponseWithData(c.Status(200), respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, user)
}
