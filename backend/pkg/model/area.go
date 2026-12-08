package model

// Area 地区 area
type Area struct {
	Id       *int64  `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Name     *string `gorm:"column:name;type:string;not null;index:uniq_area,unique,priority:2;comment:名称" json:"name"`
	ParentId *int64  `gorm:"column:parent_id;type:int;not null;index:uniq_area,unique,priority:1;comment:父级编号" json:"parentId"`
}

func (Area) TableName() string {
	return "area"
}
