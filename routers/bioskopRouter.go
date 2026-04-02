package routers

import (
	"bioskop-api/controllers"
	"github.com/gin-gonic/gin"
)

func StartServer() *gin.Engine {
	r := gin.Default()

	r.POST("/bioskop", controllers.CreateBioskop)
	r.GET("/bioskop", controllers.GetBioskop)

	return r
}