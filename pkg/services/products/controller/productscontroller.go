package ctrProducts

import (
	"go_template_v3/pkg/middleware/helper"
	mdlProducts "go_template_v3/pkg/services/products/model"
	scpProducts "go_template_v3/pkg/services/products/script"
	"strconv"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type ProductHandler struct{}

// ✅ Get all products
func (h *ProductHandler) GetAllProducts(c fiber.Ctx) error {
	products, err := scpProducts.GetAllProducts()
	if err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, "Failed to fetch products", err)
	}
	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, products)
}

// ✅ Get product by ID
func (h *ProductHandler) GetProductByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return helper.JSONResponse(c, respcode.ERR_CODE_400, "Invalid product ID")
	}

	product, err := scpProducts.GetProductByID(int64(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.JSONResponse(c, respcode.ERR_CODE_404, "Product not found")
		}
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, "Error fetching product", err)
	}

	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, product)
}

// ✅ Create new product
func (h *ProductHandler) CreateProduct(c fiber.Ctx) error {
	var product mdlProducts.Product
	if err := c.Bind().Body(&product); err != nil {
		return helper.JSONResponse(c, respcode.ERR_CODE_400, "Invalid request payload")
	}

	err := scpProducts.CreateProduct(&product)
	if err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_500, "Failed to create product", err)
	}

	return helper.JSONResponseWithData(c, respcode.SUC_CODE_201, "Product created successfully", product)
}

// ✅ Update product
func (h *ProductHandler) UpdateProduct(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return helper.JSONResponse(c, respcode.ERR_CODE_400, "Invalid product ID")
	}

	var product mdlProducts.Product
	if err := c.Bind().Body(&product); err != nil {
		return helper.JSONResponse(c, respcode.ERR_CODE_400, "Invalid request payload")
	}

	product.ProductID = int64(id) // ensure correct ID

	err = scpProducts.UpdateProduct(&product)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.JSONResponse(c, respcode.ERR_CODE_404, "Product not found")
		}
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_500, "Failed to update product", err)
	}

	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, "Product updated successfully", product)
}

// ✅ Delete product
func (h *ProductHandler) DeleteProduct(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return helper.JSONResponse(c, respcode.ERR_CODE_400, "Invalid product ID")
	}

	err = scpProducts.DeleteProduct(int64(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.JSONResponse(c, respcode.ERR_CODE_404, "Product not found")
		}
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_500, "Failed to delete product", err)
	}

	return helper.JSONResponse(c, respcode.SUC_CODE_200, "Product deleted successfully")
}
