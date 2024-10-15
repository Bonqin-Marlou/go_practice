package svcHealthcheck

import (
	"go_template_v3/pkg/middleware/helper"

	"github.com/FDSAP-Git-Org/hephaestus/apilogs"
	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
)

func HealthCheck(c fiber.Ctx) error {
	response := helper.JSONResponse(c, respcode.SUC_CODE_200, "This service is running.")
	apilogs.ApplicationLogger(c.Path(), "System", "healthCheck", "Check Health", respcode.SUC_CODE_200_MSG, nil, response)
	return response
}
