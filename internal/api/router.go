package api

import (
	"net/http"

	"github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api/slang"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func SetupRoutes(engine *gin.Engine, validate *validator.Validate) error {
	words, err := slang.NewFromFile(validate)
	if err != nil {
		return err
	}
	engine.GET("/api/yorkshireslang", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, words)
	})
	return nil
}
