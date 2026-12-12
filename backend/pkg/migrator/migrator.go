package migrator

import (
	"market-ruler/backend/initial"
	"market-ruler/backend/pkg/logger"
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
		logger.Error("数据库迁移失败", "err", err.Error())
		return err
	}
	logger.Info("数据库迁移完成", "tables", 13)
	return nil
}
