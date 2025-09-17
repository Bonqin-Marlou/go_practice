package scpFeatureOne

import (
	"go_template_v3/pkg/config"
	mdlFeatureOne "go_template_v3/pkg/services/featureOne/model"

	"gorm.io/gorm"
)

func GetAllData() *[]mdlFeatureOne.SampleModel {
	dbResult := &[]mdlFeatureOne.SampleModel{}
	config.DBConnList[2].Table("oasis.brand").Find(dbResult)
	return dbResult
}

// Create a new book
func CreateBook(book *mdlFeatureOne.Book) error {
	return config.DBConnList[0].Create(book).Error
}

// Get all books
func GetAllBooks() ([]mdlFeatureOne.Book, error) {
	var books []mdlFeatureOne.Book
	err := config.DBConnList[0].Find(&books).Error
	return books, err
}

// Get a book by ID
func GetBookByID(id string) (*mdlFeatureOne.Book, error) {
	var book mdlFeatureOne.Book
	err := config.DBConnList[0].First(&book, id).Error
	return &book, err
}

// Update a book
func UpdateBook(book *mdlFeatureOne.Book, updateData mdlFeatureOne.Book) error {
	return config.DBConnList[0].Model(book).Updates(map[string]interface{}{
		"title":  updateData.Title,
		"author": updateData.Author,
		"genre":  updateData.Genre,
		"status": updateData.Status,
	}).Error
}

// Delete a book
func DeleteBook(id string) (*gorm.DB, error) {
	result := config.DBConnList[0].Delete(&mdlFeatureOne.Book{}, id)
	return result, result.Error
}
