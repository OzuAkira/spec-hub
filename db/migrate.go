package db

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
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

	result := RouteDB.Create(GetRouteConfigs(Dissidia))

	if result.Error != nil {
		panic("Createに失敗しました")
	}
}
