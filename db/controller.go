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
	all := GetRouteConfigs(Dissidia)
	root := RouteConfig{Path: "/", Title: "dissidia"}
	return buildSidebar(all, root)
}

func buildSidebar(all []RouteConfig, parent RouteConfig) []SidebarElement {
	var ans []SidebarElement
	for _, rc := range all {
		if path.Dir(rc.Path) == parent.Path {
			ans = append(ans, SidebarElement{
				This:    rc,
				Project: Dissidia,
				Parent:  parent,
				Childs:  buildSidebar(all, rc),
			})
		}
	}
	return ans
}
