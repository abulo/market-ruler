package model

// Block 板块 block
type Block struct {
	Id   *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Code *string `gorm:"column:code;type:string;not null;index:uniq_block,unique;comment:编码" json:"code"`
	Name *string `gorm:"column:name;type:string;not null;index:idx_block,priority:1;comment:名称" json:"name"`
	Kind *int32  `gorm:"column:kind;type:int;not null;index:idx_block,priority:2;default:0;comment:类型" json:"kind"`
}

func (Block) TableName() string {
	return "block"
}
