package model

import "market-ruler/backend/pkg/null"

// Product 产品 product
type Product struct {
	Id         *int64        `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Name       *string       `gorm:"column:name;type:string;not null;index:uniq_product,unique;comment:名称" json:"name"`
	Creator    null.String   `gorm:"column:creator;type:string;comment:创建人" json:"creator"`
	CreateTime null.DateTime `gorm:"column:create_time;type:datetime;comment:创建时间" json:"createTime"`
	Updater    null.String   `gorm:"column:updater;type:string;comment:更新人" json:"updater"`
	UpdateTime null.DateTime `gorm:"column:update_time;type:datetime;comment:更新时间" json:"updateTime"`
}

func (Product) TableName() string {
	return "product"
}
