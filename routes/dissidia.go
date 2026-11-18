package routes

import (
	"net/http"
	"github.com/gin-gonic/gin"

	"spec_hub/routes/model"
)

func registerRoutes(group *gin.RouterGroup, routeConfigs []model.RouteConfig){

	for _, routeConfig := range routeConfigs {
		rcfg := routeConfig

		group.GET(rcfg.Path, func(c *gin.Context){
			c.HTML(http.StatusOK, "page.html", gin.H{
				"Title": rcfg.Title,
				"MenuItems": model.GetSidebarItems(),
			})
		})
	}
}

func SetupRouterDissidia(r *gin.Engine) {


	dissidia := r.Group("/dissidia")
	{
		dissidia.GET("/", func(c *gin.Context){
			c.HTML(http.StatusOK, "top.html", gin.H{
				"Title": "dissidia",
				"MenuItems": model.GetSidebarItems(),
			})
		})

		system := dissidia.Group("/system")
		{
			//ルート
			system.GET("/", func(c *gin.Context){
				c.HTML(http.StatusOK, "top.html", gin.H{
					"Title": "dissidia",
					"MenuItems": model.GetSidebarItems(),
				})
			})

			registerRoutes(system, []model.RouteConfig{
				{Path: "/scene-transition-and-di", Title: "シーン遷移・DI"},
				{Path: "/master-data", Title: "マスターデータ"},
			})
		}
	}
}