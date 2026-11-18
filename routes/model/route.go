package model

type SidebarItem struct 
{
	Name string
	URL string
}

func GetSidebarItems() []SidebarItem {
	return []SidebarItem{
		{Name: "ホーム", URL: "/dissidia"},
		{Name: "システム", URL: "/dissidia/system"},
		{Name: "設計判断", URL: "/dissidia/judge"},
		{Name: "ゲームデータ", URL: "/dissidia/data"},
	}
}

type RouteConfig struct {
	Path string
	Title string

}
