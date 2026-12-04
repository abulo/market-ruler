package model

// StockArea 股票地区 stock_area
type StockArea struct {
	Id     *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol *string `gorm:"column:symbol;type:string;size:64;index:uniq_stock_area,unique,priority:1;not null;comment:股票代码" json:"symbol"`
	AreaId *int64  `gorm:"column:area_id;type:int;index:uniq_stock_area,unique,priority:2;not null;comment:地区" json:"areaId"`
}

func (StockArea) TableName() string {
	return "stock_area"
}
