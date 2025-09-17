package scpProducts

import (
	"go_template_v3/pkg/config"
	mdlProducts "go_template_v3/pkg/services/products/model"
)

// Fetch all product details from the VIEW
func GetAllProducts() ([]mdlProducts.ProductDetail, error) {
	var products []mdlProducts.ProductDetail
	err := config.DBConnList[0].Find(&products).Error
	return products, err
}

// Fetch product by ID
func GetProductByID(id int64) (*mdlProducts.ProductDetail, error) {
	var product mdlProducts.ProductDetail
	err := config.DBConnList[0].First(&product, "productid = ?", id).Error
	return &product, err
}

// Create new product
func CreateProduct(product *mdlProducts.Product) error {
	return config.DBConnList[0].Create(product).Error
}

// Update product
func UpdateProduct(*mdlProducts.Product) error {
	var product mdlProducts.Product
	return config.DBConnList[0].Save(product).Error
}

// Delete product
func DeleteProduct(id int64) error {
	return config.DBConnList[0].Delete(&mdlProducts.Product{}, id).Error
}
