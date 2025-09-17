package mdlsuppliers

// Supplier represents the suppliers table
type Supplier struct {
	SupplierID   int64  `json:"supplier_id" gorm:"column:supplierid;primaryKey"`
	SupplierName string `json:"supplier_name" gorm:"column:suppliername"`
	ContactName  string `json:"contact_name" gorm:"column:contactname"`
	Address      string `json:"address" gorm:"column:address"`
	City         string `json:"city" gorm:"column:city"`
	PostalCode   string `json:"postal_code" gorm:"column:postalcode"`
	Country      string `json:"country" gorm:"column:country"`
	Phone        string `json:"phone" gorm:"column:phone"`
}

// TableName sets the insert table name for this struct type
func (Supplier) TableName() string {
	return "suppliers"
}
