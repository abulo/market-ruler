package migrator

import (
	"log"
	"market-ruler/backend/initial"
	"market-ruler/backend/pkg/model"
)

func Migrate() error {
	if err := initial.Global.Proxy().GetSQLite().AutoMigrate(&model.Stock{}); err != nil {
		log.Printf("AutoMigrate stock 失败: %v", err)
		return err
	}
	if err := initial.Global.Proxy().GetSQLite().AutoMigrate(&model.StockExt{}); err != nil {
		log.Printf("AutoMigrate stock_ext 失败: %v", err)
		return err
	}
	return nil
}
