package mdlcategories

// Category represents the categories table
type Category struct {
	CategoryID   int64  `json:"category_id" gorm:"column:categoryid;primaryKey"`
	CategoryName string `json:"category_name" gorm:"column:categoryname"`
	Description  string `json:"description" gorm:"column:description"`
}

// TableName sets the insert table name for this struct type
func (Category) TableName() string {
	return "categories"
}
