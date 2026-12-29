package db

import (
	"time"

	"gorm.io/gorm"
)

type RouteConfig struct {
	gorm.Model
	Path  string `gorm:"uniqueIndex"`
	Title string
}

type SeedKey int

const (
	Dissidia SeedKey = iota
)

type SidebarElement struct {
	This    RouteConfig
	Project SeedKey
	Parent  RouteConfig
	Childs  []SidebarElement
}

type User struct {
	gorm.Model
	Name         string `gorm:"not null;uniqueIndex"`
	PasswordHash string `gorm:"not null" json:"-"` // 平文は保存しない
}

type PageRevision struct {
	ID            uint `gorm:"primaryKey"`
	RouteConfigID uint `gorm:"not null;uniqueIndex:idx_page_version"`
	RouteConfig   RouteConfig
	Version       int    `gorm:"not null;uniqueIndex:idx_page_version"`
	Body          string `gorm:"type:text;not null"`
	UserID        uint   `gorm:"not null"`
	User          User
	CreatedAt     time.Time
}
