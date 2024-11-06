package ctrFeatureOne

import (
	"go_template_v3/pkg/middleware/helper"
	scpFeatureOne "go_template_v3/pkg/services/featureOne/script"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
)

func GetSampleData(c fiber.Ctx) error {
	dbResponse := scpFeatureOne.GetAllData()
	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, dbResponse)
}
