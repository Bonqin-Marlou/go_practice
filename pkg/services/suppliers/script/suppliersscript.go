package scpsuppliers

import (
	"go_template_v3/pkg/config"
	mdlsuppliers "go_template_v3/pkg/services/suppliers/model"
)

// Fetch all product details from the VIEW
func GetAllSuppliers() ([]mdlsuppliers.Supplier, error) {
	var suppliers []mdlsuppliers.Supplier
	err := config.DBConnList[0].Find(&suppliers).Error
	return suppliers, err
}
