package db

import (
	"path"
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

		var parent RouteConfig
		parentPath := path.Dir(this.Path)
		if parentPath == "/" {
			// 最上位（/system, /gamedata, /juge）の親はDBにない
			parent = RouteConfig{Path: "/", Title: "dissidia"}
		} else if err := RouteDB.Where("Path = ?", parentPath).First(&parent).Error; err != nil {
			panic("ParentPathの検索に失敗 ParentPath: " + parentPath + " err: " + err.Error())
		}

		var childs []RouteConfig
		err := RouteDB.Where("Path LIKE ? AND Path NOT LIKE ?", this.Path+"/%", this.Path+"/%/%").Find(&childs).Error
		if err != nil {
			panic("Childsの検索に失敗")
		}

		sidebarElement := SidebarElement{This: this, Project: Dissidia, Parent: parent, Childs: childs}
		ans = append(ans, sidebarElement)
	}
	return ans
}
