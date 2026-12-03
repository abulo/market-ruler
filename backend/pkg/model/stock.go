package model

import "market-ruler/backend/pkg/null"

// Stock 股票 stock
type Stock struct {
	Id         *int64        `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol     *string       `gorm:"column:symbol;type:string;size:64;index:uniq_stock_symbol,unique;not null;comment:股票代码" json:"symbol"`
	Code       *string       `gorm:"column:code;type:string;size:64;index:idx_stock_list,priority:3;not null;comment:股票简码" json:"code"`
	Name       *string       `gorm:"column:name;type:string;size:128;index:idx_stock_list,priority:4;not null;comment:股票名称" json:"name"`
	Kind       *int          `gorm:"column:kind;type:int;index:idx_stock_list,priority:2;not null;comment:股票类型" json:"kind"`
	State      *int          `gorm:"column:state;type:int;index:idx_stock_list,priority:1;not null;comment:股票状态" json:"state"`
	Creator    null.String   `gorm:"column:creator;type:string;comment:创建人" json:"creator"`
	CreateTime null.DateTime `gorm:"column:create_time;type:datetime;comment:创建时间" json:"createTime"`
	Updater    null.String   `gorm:"column:updater;type:string;comment:更新人" json:"updater"`
	UpdateTime null.DateTime `gorm:"column:update_time;type:datetime;comment:更新时间" json:"updateTime"`
}

func (Stock) TableName() string {
	return "stock"
}
