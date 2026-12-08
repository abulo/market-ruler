package model

// Product 产品 product
type Product struct {
	Id   *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Name *string `gorm:"column:name;type:string;not null;index:uniq_product,unique;comment:名称" json:"name"`
}

func (Product) TableName() string {
	return "product"
}
