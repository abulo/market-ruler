package migrator

import (
	"log"
	"market-ruler/backend/initial"
	"market-ruler/backend/pkg/model"
)

func Migrate() error {
	if err := initial.Global.Proxy().GetSQLite().AutoMigrate(
		&model.Stock{},
		&model.StockExt{},
		&model.Area{},
		&model.StockArea{},
		&model.Industry{},
		&model.StockIndustry{},
		&model.Product{},
		&model.StockProduct{},
		&model.Block{},
		&model.StockBlock{},
		&model.StockCompete{},
		&model.Company{},
		&model.StockCompany{},
	); err != nil {
		log.Printf("AutoMigrate 失败: %v", err)
		return err
	}
	return nil
}
