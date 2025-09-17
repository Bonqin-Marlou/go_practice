package scpcategories

import (
	"go_template_v3/pkg/config"
	mdlsuppliers "go_template_v3/pkg/services/categories/model"
)

// Fetch all product details from the VIEW
func GetAllCategories() ([]mdlsuppliers.Category, error) {
	var categories []mdlsuppliers.Category
	err := config.DBConnList[0].Find(&categories).Error
	return categories, err
}
