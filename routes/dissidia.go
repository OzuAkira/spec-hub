package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type MenuItems struct 
{
	Name string
	URL string
}
func SetupRouterDissidia(r *gin.Engine) {

	menuItems := []MenuItems{
		{Name: "ホーム", URL: "/dissidia"},
		{Name: "システム", URL: "/dissidia/system"},
		{Name: "設計判断", URL: "/dissidia/judge"},
		{Name: "ゲームデータ", URL: "/dissidia/data"},
	}

	dissidia := r.Group("/dissidia")
	{
		dissidia.GET("/", func(c *gin.Context){
			c.HTML(http.StatusOK, "top.html", gin.H{
				"Title": "dissidia",
				"MenuItems": menuItems,
			})
		})

		system := dissidia.Group("/system")
		{
			system.GET("/", func(c *gin.Context){
				c.HTML(http.StatusOK, "top.html", gin.H{
					"Title": "dissidia",
					"MenuItems": menuItems,
				})
			})
		}

		judge := dissidia.Group("/judge")
		{
			judge.GET("/", func(c *gin.Context){
				c.HTML(http.StatusOK, "top.html", gin.H{
					"Title": "dissidia",
					"MenuItems": menuItems,
				})
			})
		}

		data := dissidia.Group("/data")
		{
			data.GET("/", func(c *gin.Context){
				c.HTML(http.StatusOK, "top.html", gin.H{
					"Title": "dissidia",
					"MenuItems": menuItems,
				})
			})
		}
	}
}