package helper

import (
	"go_template_v3/pkg/global/model"

	"github.com/FDSAP-Git-Org/hephaestus/utils"
	"github.com/gofiber/fiber/v3"
)

func JSONResponse(c fiber.Ctx, retCode, retMessage string) error {
	return c.JSON(model.Response{
		ResponseTime: utils.GetResponseTime(c),
		Device:       string(c.Context().UserAgent()),
		RetCode:      retCode,
		Message:      retMessage,
	})
}

func JSONResponseWithData(c fiber.Ctx, retCode, retMessage string, data interface{}) error {
	return c.JSON(model.Response{
		ResponseTime: utils.GetResponseTime(c),
		Device:       string(c.Context().UserAgent()),
		RetCode:      retCode,
		Message:      retMessage,
		Data:         data,
	})
}

func JSONResponseWithError(c fiber.Ctx, retCode, retMessage string, err error) error {
	return c.JSON(model.Response{
		ResponseTime: utils.GetResponseTime(c),
		Device:       string(c.Context().UserAgent()),
		RetCode:      retCode,
		Message:      retMessage,
		Error:        err.Error(),
	})
}
