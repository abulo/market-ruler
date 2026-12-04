package model

// StockProduct 股票概念 stock_product
type StockProduct struct {
	Id        *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol    *string `gorm:"column:symbol;type:string;size:64;index:uniq_stock_product,unique,priority:1;not null;comment:股票代码" json:"symbol"`
	ProductId *int64  `gorm:"column:product_id;type:int;index:uniq_stock_product,unique,priority:2;not null;comment:产品编号" json:"productId"`
}

func (StockProduct) TableName() string {
	return "stock_product"
}
