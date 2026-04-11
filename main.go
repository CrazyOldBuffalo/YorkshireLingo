package main

import (
	"net/http"

	"github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api"
	"github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/validation"
	"github.com/gin-gonic/gin"
)

func main() {
	validator, err := validation.New()
	if err != nil {
		panic(err)
	}
	r := gin.Default()
	r.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	if err := api.SetupRoutes(r, validator); err != nil {
		panic(err)
	}
	if err := r.Run(); err != nil {
		panic(err)
	}
}
