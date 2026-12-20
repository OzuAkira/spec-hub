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

	for _, routeConfig := range routeConfigs {
		rcfg := routeConfig

		r.GET(rcfg.Path, func(c *gin.Context) {
			c.HTML(http.StatusOK, "page.html", gin.H{
				"Title":     rcfg.Title,
				"MenuItems": db.GetSibebarElement(db.Dissidia),
			})
		})
	}
}
