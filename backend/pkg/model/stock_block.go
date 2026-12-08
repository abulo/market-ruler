package model

import "market-ruler/backend/pkg/null"

// StockBlock 板块成分股 stock_block
type StockBlock struct {
	Id      *int64        `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol  *string       `gorm:"column:symbol;type:string;not null;index:uniq_stock_block,unique,priority:1;comment:股票代码" json:"symbol"`
	Code    *string       `gorm:"column:code;type:string;not null;index:uniq_stock_block,unique,priority:2;comment:板块代码" json:"code"`
	Deleted *int32        `gorm:"column:deleted;type:int;not null;default:0;index:idx_stock_block,priority:2;comment:状态" json:"deleted"`
	Weight  *int32        `gorm:"column:weight;type:int;not null;default:0;index:idx_stock_block,priority:1;comment:权重" json:"weight"`
	InDate  null.DateTime `gorm:"column:in_date;type:datetime;comment:加入时间" json:"inDate"`
	OutDate null.DateTime `gorm:"column:out_date;type:datetime;comment:删除时间" json:"outDate"`
}

func (StockBlock) TableName() string {
	return "stock_block"
}
