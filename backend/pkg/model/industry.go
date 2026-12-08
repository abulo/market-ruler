package model

// Industry 行业 industry
type Industry struct {
	Id       *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Name     *string `gorm:"column:name;type:string;not null;index:uniq_industry,unique,priority:2;comment:名称" json:"name"`
	ParentId *int64  `gorm:"column:parent_id;type:int;not null;index:uniq_industry,unique,priority:1;comment:父级编号" json:"parentId"`
	Level    *int32  `gorm:"column:level;type:int;not null;comment:等级" json:"level"`
}

func (Industry) TableName() string {
	return "industry"
}
