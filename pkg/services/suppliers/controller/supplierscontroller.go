package ctrsuppliers

import (
	"go_template_v3/pkg/middleware/helper"
	scrpsuppliers "go_template_v3/pkg/services/suppliers/script"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
)

type SupplierHandler struct{}

// ✅ Get all products
func (h *SupplierHandler) GelAllSuppliers(c fiber.Ctx) error {
	products, err := scrpsuppliers.GetAllSuppliers()
	if err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, "Failed to fetch suppliers", err)
	}
	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, products)
}
