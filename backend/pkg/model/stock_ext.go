package model

import "market-ruler/backend/pkg/null"

// StockExt 股票扩展 stock_ext
type StockExt struct {
	Id            *int64        `gorm:"primaryKey;autoIncrement;column:id;type:int;not null;comment:编号" json:"id"`
	Symbol        *string       `gorm:"column:symbol;type:string;size:64;index:uniq_stock_ext,unique;not null;comment:股票代码" json:"symbol"`
	Py            null.String   `gorm:"column:py;type:string;size:64;comment:拼音" json:"py"`
	Country       null.String   `gorm:"column:country;type:string;comment:国家" json:"country"`
	Exchange      null.String   `gorm:"column:exchange;type:string;comment:交易所" json:"exchange"`
	Market        null.Int      `gorm:"column:market;type:int;comment:板块(主板/创业板/科创板/北交所)" json:"market"`
	Risk          null.Int      `gorm:"column:risk;type:int;comment:风险" json:"risk"`
	ListDate      null.DateTime `gorm:"column:list_date;type:datetime;comment:上市时间" json:"listDate"`
	DelistDate    null.DateTime `gorm:"column:delist_date;type:datetime;comment:退市时间" json:"delistDate"`
	Actual        null.String   `gorm:"column:actual;type:string;comment:实控者" json:"actual"`
	Ownership     null.String   `gorm:"column:ownership;type:string;comment:所有制类型" json:"ownership"`
	Fullname      null.String   `gorm:"column:fullname;type:string;comment:全名" json:"fullname"`
	MainBusiness  null.String   `gorm:"column:main_business;type:text;comment:主要业务" json:"mainBusiness"`
	BusinessScope null.String   `gorm:"column:business_scope;type:text;comment:经营范围" json:"businessScope"`
	Describe      null.String   `gorm:"column:describe;type:text;comment:描述" json:"describe"`
	Website       null.String   `gorm:"column:website;type:string;comment:网站" json:"website"`
	Focus         null.String   `gorm:"column:focus;type:text;comment:观点" json:"focus"`
	Address       null.String   `gorm:"column:address;type:string;comment:地址" json:"address"`
	Phone         null.String   `gorm:"column:phone;type:string;comment:电话" json:"phone"`
	Price         null.Float64  `gorm:"column:price;type:float;comment:IPO价格" json:"price"`
	// AreaId        null.Int64    `gorm:"column:area_id;type:int;comment:地区" json:"areaId,omitempty"`
	// IndustryId    null.Int64    `gorm:"column:industry_id;type:int;comment:行业" json:"industryId,omitempty"`
	Creator    null.String   `gorm:"column:creator;type:string;comment:创建人" json:"creator"`
	CreateTime null.DateTime `gorm:"column:create_time;type:datetime;comment:创建时间" json:"createTime"`
	Updater    null.String   `gorm:"column:updater;type:string;comment:更新人" json:"updater"`
	UpdateTime null.DateTime `gorm:"column:update_time;type:datetime;comment:更新时间" json:"updateTime"`
}

func (StockExt) TableName() string {
	return "stock_ext"
}
