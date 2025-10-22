package main

import (
	"ascendeum_api_server/controller"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	e.POST("/user", controller.HandleUser)
	e.POST("/user/channels", controller.HandleUserChannel)
	e.POST("/user/metrics", controller.HandleUserWithMetrics)

	e.Logger.Fatal(e.Start(":8080"))
}
