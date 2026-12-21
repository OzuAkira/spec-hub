package routes

import (
	"net/http"
	"spec_hub/db"

	"github.com/gin-gonic/gin"
)

func SetupRouterDissidia(r *gin.Engine) {
	var routeConfigs []db.RouteConfig
	err := db.RouteDB.Find(&routeConfigs).Error
	if err != nil {
		return
	}
	dissidia := r.Group("/dissidia")
	{
		dissidia.GET("/", func(c *gin.Context) {
			c.HTML(http.StatusOK, "top.html", gin.H{
				"Title":     "dissidia",
				"MenuItems": db.GetSibebarElement(db.Dissidia),
			})
		})

		for _, routeConfig := range routeConfigs {
			rcfg := routeConfig

			dissidia.GET(rcfg.Path, func(c *gin.Context) {
				c.HTML(http.StatusOK, "page.html", gin.H{
					"Title":     rcfg.Title,
					"MenuItems": db.GetSibebarElement(db.Dissidia),
				})
			})
		}
	}

}
