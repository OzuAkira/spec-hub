package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"spec_hub/db"
	"spec_hub/routes"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {

	gormdb, err := gorm.Open(sqlite.Open("db.test"), &gorm.Config{})
	if err != nil {
		panic(fmt.Errorf("データベースへの接続に失敗しました: %w", err))
	}

	gormdb.AutoMigrate(&db.Route{})

	if err := db.Seed(gormdb); err != nil {
		panic(err)
	}

	r := gin.Default()

	// ★ 重要: 静的ファイル配信の設定
	// 第1引数: URL上のパス (/static/...)
	// 第2引数: 実際のフォルダパス (./static)
	r.Static("/static", "./static")

	// HTMLテンプレートの読み込み
	r.LoadHTMLGlob("templates/*.html")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Title": "トップページ",
		})
	})

	routes.SetupRouterDissidia(r)

	r.Run(":8080")
}
