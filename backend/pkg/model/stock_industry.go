package model

// StockIndustry 股票行业 stock_industry
type StockIndustry struct {
	Id         *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol     *string `gorm:"column:symbol;type:string;size:64;index:uniq_stock_industry,unique,priority:1;not null;comment:股票代码" json:"symbol"`
	IndustryId *int64  `gorm:"column:industry_id;type:int;index:uniq_stock_industry,unique,priority:2;not null;comment:行业" json:"industryId"`
}

func (StockIndustry) TableName() string {
	return "stock_industry"
}
