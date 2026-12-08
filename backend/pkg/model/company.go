package model

import "market-ruler/backend/pkg/null"

// Company 公司 company
type Company struct {
	Id           *int64      `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Name         *string     `gorm:"column:name;type:string;not null;index:idx_company;comment:名称" json:"name"`
	Code         *string     `gorm:"column:code;type:string;not null;index:uniq_company,unique;comment:编号" json:"code"`
	MainBusiness null.String `gorm:"column:main_business;type:text;comment:主要业务" json:"mainBusiness"`
}

func (Company) TableName() string {
	return "company"
}
