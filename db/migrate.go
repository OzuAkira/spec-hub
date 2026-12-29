package db

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var MainDB *gorm.DB

func Setup() error {
	var err error
	MainDB, err = gorm.Open(sqlite.Open(
		"main.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
	), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("DB接続に失敗: %w", err)
	}

	if err := MainDB.AutoMigrate(&RouteConfig{}, &User{}, &PageRevision{}); err != nil {
		return fmt.Errorf("マイグレーションに失敗: %w", err)
	}

	if err := seedRoutes(); err != nil {
		return fmt.Errorf("seed投入に失敗: %w", err)
	}
	return nil
}

func seedRoutes() error {
	return MainDB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "path"}},
		DoUpdates: clause.AssignmentColumns([]string{"title"}),
	}).Create(GetRouteConfigs(Dissidia)).Error
}
