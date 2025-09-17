package ctrFeatureOne

import (
	"go_template_v3/pkg/middleware/helper"
	mdlFeatureOne "go_template_v3/pkg/services/featureOne/model"
	scpFeatureOne "go_template_v3/pkg/services/featureOne/script"
	"go_template_v3/pkg/services/featureOne/validator"

	"github.com/FDSAP-Git-Org/hephaestus/respcode"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func GetSampleData(c fiber.Ctx) error {
	dbResponse := scpFeatureOne.GetAllData()
	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, dbResponse)
}

type BookHandler struct{}

// CreateBook controller
func (h *BookHandler) CreateBook(c fiber.Ctx) error {
	var book mdlFeatureOne.Book
	if err := c.Bind().Body(&book); err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_400, "Invalid request payload", err)
	}

	// ✅ Call validator
	if err := validator.ValidateBookInput(book); err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_400, "Validation failed", err)
	}

	if err := scpFeatureOne.CreateBook(&book); err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_303, respcode.ERR_CODE_303_MSG, err)
	}

	return helper.JSONResponseWithData(c, respcode.SUC_CODE_203, respcode.SUC_CODE_203_MSG, book)
}

// Get all books
func (h *BookHandler) GetBooks(c fiber.Ctx) error {
	books, err := scpFeatureOne.GetAllBooks()
	if err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, respcode.ERR_CODE_302_MSG, err)
	}
	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, books)
}

// Get book by ID
func (h *BookHandler) GetBookByID(c fiber.Ctx) error {
	id := c.Params("id")

	book, err := scpFeatureOne.GetBookByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.JSONResponse(c, respcode.ERR_CODE_404, respcode.ERR_CODE_404_MSG)
		}
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, respcode.ERR_CODE_302_MSG, err)
	}

	return helper.JSONResponseWithData(c, respcode.SUC_CODE_200, respcode.SUC_CODE_200_MSG, book)
}

// Update book

func (h *BookHandler) UpdateBook(c fiber.Ctx) error {
	id := c.Params("id")

	book, err := scpFeatureOne.GetBookByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return helper.JSONResponse(c, respcode.ERR_CODE_404, respcode.ERR_CODE_404_MSG)
		}
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_302, respcode.ERR_CODE_302_MSG, err)
	}

	var updateData mdlFeatureOne.Book
	if err := c.Bind().Body(&updateData); err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_400, "Invalid request payload", err)
	}

	// ✅ Validate before updating
	if err := validator.ValidateBookInput(updateData); err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_400, "Validation failed", err)
	}

	if err := scpFeatureOne.UpdateBook(book, updateData); err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_330, respcode.ERR_CODE_330_MSG, err)
	}

	return helper.JSONResponseWithData(c, respcode.SUC_CODE_204, respcode.SUC_CODE_204_MSG, book)
}

// Delete book
func (h *BookHandler) DeleteBook(c fiber.Ctx) error {
	id := c.Params("id")

	result, err := scpFeatureOne.DeleteBook(id)
	if err != nil {
		return helper.JSONResponseWithError(c, respcode.ERR_CODE_331, respcode.ERR_CODE_331_MSG, err)
	}

	if result.RowsAffected == 0 {
		return helper.JSONResponse(c, respcode.ERR_CODE_404, respcode.ERR_CODE_404_MSG)
	}

	return helper.JSONResponse(c, respcode.SUC_CODE_200, "Book deleted successfully")
}
