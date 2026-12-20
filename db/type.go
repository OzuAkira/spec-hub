package db

import (
	"gorm.io/gorm"
)

type RouteConfig struct {
	gorm.Model
	Path  string
	Title string
}

type SeedKey int

const (
	Dissidia SeedKey = iota
)

type SidebarElement struct {
	gorm.Model
	This    RouteConfig
	Project SeedKey
	Parent  RouteConfig
	Childs  []RouteConfig
}
