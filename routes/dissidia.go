package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouterDissidia(r *gin.Engine) {
	dissidia := r.Group("/dissidia")
	{
		dissidia.GET("/", func(c *gin.Context){
			c.HTML(http.StatusOK, "top.html", gin.H{
				"Title": "dissidia",
				"MenuItems": []map[string]string{
                    {"Name": "ホーム", "URL": "/"},
                    {"Name": "戦績", "URL": "/dissidia"},
                },
			})
		})
	}
}