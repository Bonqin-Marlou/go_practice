package mdlproducts

// ✅ For READ (from VIEW `product_details`)
type ProductDetail struct {
	ProductID    int64   `json:"productid" gorm:"column:productid"`
	ProductName  string  `json:"productname" gorm:"column:productname"`
	SupplierName string  `json:"suppliername" gorm:"column:suppliername"`
	CategoryName string  `json:"categoryname" gorm:"column:categoryname"`
	Unit         string  `json:"unit" gorm:"column:unit"`
	Price        float64 `json:"price" gorm:"column:price"`
}

// ✅ For WRITE (insert/update/delete in TABLE `products`)
type Product struct {
	ProductID   int64   `json:"productid" gorm:"column:productid;primaryKey;autoIncrement"`
	ProductName string  `json:"productname" gorm:"column:productname;not null"`
	SupplierID  int64   `json:"supplierid" gorm:"column:supplierid"`
	CategoryID  int64   `json:"categoryid" gorm:"column:categoryid"`
	Unit        string  `json:"unit" gorm:"column:unit"`
	Price       float64 `json:"price" gorm:"column:price"`
}
