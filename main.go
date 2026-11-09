package main

import (
    "github.com/gin-gonic/gin"
)

func main() {
    // Ginのデフォルトのルーターを作成
    r := gin.Default()

    // "/ping" というURLにアクセスされたときの処理を定義
    r.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "pong",
        })
    })

    // サーバーを起動 (デフォルトは http://localhost:8080)
    r.Run() 
}