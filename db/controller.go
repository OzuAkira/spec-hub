package db

import (
	"path/filepath"
)

func GetSibebarElement(key SeedKey) []SidebarElement {
	switch key {
	case Dissidia:
		return getDissidiaSidebarElement()
	}
	return nil
}

func getDissidiaSidebarElement() []SidebarElement {
	var ans []SidebarElement
	for _, routeConfig := range GetRouteConfigs(Dissidia) {

		this := routeConfig

		var parentPath string
		var parent RouteConfig
		if this.Path == "/system" || this.Path == "/gamedata" || this.Path == "/juge" {
			parentPath = "/dissidia"
		} else {
			parentPath = filepath.Dir(this.Path)
		}
		err := RouteDB.Where("Path = ?", parentPath).First(&parent).Error
		if err != nil {
			panic("ParentPathの検索に失敗")
		}

		var childs []RouteConfig
		err = RouteDB.Where("Path LIKE ? AND Path NOT LIKE ?", this.Path+"/%", this.Path+"/%/%").Find(&childs).Error
		if err != nil {
			panic("Childsの検索に失敗")
		}

		sidebarElement := SidebarElement{This: this, Project: Dissidia, Parent: parent, Childs: childs}
		ans = append(ans, sidebarElement)
	}
	return ans
}
