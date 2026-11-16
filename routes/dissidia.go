package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouterDissidia(r *gin.Engine) {
	dissidia := r.Group("/dissidia")
	{
		dissidia.GET("/", func(c *gin.Context){
			c.HTML(http.StatusOK, "top.html", nil)
		})
	}
}