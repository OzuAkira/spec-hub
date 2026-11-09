package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// ★ 重要: 静的ファイル配信の設定
	// 第1引数: URL上のパス (/static/...)
	// 第2引数: 実際のフォルダパス (./static)
	r.Static("/static", "./static")

	// HTMLテンプレートの読み込み
	r.LoadHTMLFiles("templates/base.html", "templates/index.html")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Title": "トップページ",
		})
	})

	r.Run(":8080")
}