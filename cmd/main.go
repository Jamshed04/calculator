package main

import (
	"calculator/internal/calculationService"
	"calculator/internal/db"
	"calculator/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
)

func main() {
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Could not connect to DB: %v", err)
	}

	calcRepo := calculationService.NewCalculationRepository(database)
	calcService := calculationService.NewcalculationService(calcRepo)
	calcHandlers := handlers.NewCalculationHandler(calcService)
	yooHandler := handlers.NewYooKassaHandler("1186118", "test_UCx0hVMVR6eFWQeKTInVjxvxN6dREohT7MAxlWODRQA")

	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	e.GET("/calculations", calcHandlers.GetCalculations)
	e.POST("/calculations", calcHandlers.PostCalculation)
	e.PATCH("/calculations/:id", calcHandlers.PatchCalculation)
	e.DELETE("/calculations/:id", calcHandlers.DeleteCalculation)
	e.POST("/yookassa/test", yooHandler.CreateTestPayment)
	e.POST("/yookassa/notifacion", yooHandler.Notification)

	e.Start("localhost:8089")
}
