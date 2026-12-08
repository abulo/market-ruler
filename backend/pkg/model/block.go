package model

import "market-ruler/backend/pkg/null"

// Block 板块 block
type Block struct {
	Id         *int64        `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Code       *string       `gorm:"column:code;type:string;not null;index:uniq_block,unique;comment:编码" json:"code"`
	Name       *string       `gorm:"column:name;type:string;not null;index:idx_block,priority:1;comment:名称" json:"name"`
	Kind       *int          `gorm:"column:kind;type:int;not null;index:idx_block,priority:2;default:0;comment:类型" json:"kind"`
	Creator    null.String   `gorm:"column:creator;type:string;comment:创建人" json:"creator"`
	CreateTime null.DateTime `gorm:"column:create_time;type:datetime;comment:创建时间" json:"createTime"`
	Updater    null.String   `gorm:"column:updater;type:string;comment:更新人" json:"updater"`
	UpdateTime null.DateTime `gorm:"column:update_time;type:datetime;comment:更新时间" json:"updateTime"`
}

func (Block) TableName() string {
	return "block"
}
