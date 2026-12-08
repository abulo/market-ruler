package model

import "market-ruler/backend/pkg/null"

// StockCompany 参股公司 stock_company
type StockCompany struct {
	Id       *int64       `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol   *string      `gorm:"column:symbol;type:string;size:64;index:uniq_stock_company,unique,priority:1;not null;comment:股票代码" json:"symbol"`
	Code     *string      `gorm:"column:code;type:string;size:64;index:uniq_stock_company,unique,priority:2;not null;comment:公司代码" json:"code"`
	Kind     *string      `gorm:"column:kind;type:string;not null;comment:参股类型" json:"kind"`
	Rate     null.Float64 `gorm:"column:rate;type:string;comment:占比" json:"rate"`
	Invest   null.Float64 `gorm:"column:invest;type:string;comment:投资金额" json:"invest"`
	Register null.Float64 `gorm:"column:register;type:string;comment:注册资本" json:"register"`
	Net      null.Float64 `gorm:"column:net;type:string;comment:净利润" json:"net"`
	Weight   *int32       `gorm:"column:weight;type:int;not null;default:0;index:idx_stock_company;comment:权重" json:"weight"`
}

func (StockCompany) TableName() string {
	return "stock_company"
}
