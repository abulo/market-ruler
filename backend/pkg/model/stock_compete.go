package model

// StockCompete 股票竞品 stock_compete
type StockCompete struct {
	Id     *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol *string `gorm:"column:symbol;type:string;size:64;index:uniq_stock_compete,unique,priority:1;not null;comment:股票代码" json:"symbol"`
	Code   *string `gorm:"column:code;type:string;size:64;index:uniq_stock_compete,unique,priority:2;not null;comment:竞品代码" json:"code"`
}

func (StockCompete) TableName() string {
	return "stock_compete"
}
