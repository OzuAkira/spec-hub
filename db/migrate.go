package db

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var RouteDB gorm.DB

func SetupSidebarDB() {
	var err error

	routeDB, err := gorm.Open(sqlite.Open("sidebar.db"), &gorm.Config{})

	if err != nil {
		panic("データベースへの接続に失敗しました")
	}
	RouteDB = *routeDB

	RouteDB.AutoMigrate(&RouteConfig{})

	result := RouteDB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "path"}},             // どの列でOnConflictで重複を見るか
		DoUpdates: clause.AssignmentColumns([]string{"title"}), // OnConflictがTrueだったら何を更新するか
	}).Create(GetRouteConfigs(Dissidia))

	if result.Error != nil {
		panic("Createに失敗しました")
	}
}
