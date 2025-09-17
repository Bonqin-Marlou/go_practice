package ctrcategories

import (
	"go_template_v3/pkg/middleware/helper"
	scpcategories "go_template_v3/pkg/services/categories/script"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
)

type CategoriesHandler struct{}

// ✅ Get all products
func (h *CategoriesHandler) GetAllCategories(c fiber.Ctx) error {
	products, err := scpcategories.GetAllCategories()
	if err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, "Failed to fetch categories", err)
	}
	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, products)
}
