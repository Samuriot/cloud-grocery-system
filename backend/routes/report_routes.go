package routes

import (
	"4910/api/handlers"
	"4910/api/middleware"
	"4910/api/repository"
	"4910/api/services"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
)

// SetupReportRoutes configures all report-related routes.
func SetupReportRoutes(app *fiber.App, dynamoClient *dynamodb.Client, s3Client *s3.Client) {
	reportRepo := repository.NewReportRepository(dynamoClient, s3Client)
	reportService := services.NewReportService(reportRepo)
	reportHandler := handlers.NewReportHandler(reportService)

	reportGroup := app.Group("/api/reports")

	// Authenticated routes
	protected := reportGroup.Group("", middleware.CognitoAuth())
	protected.Get("/schedules", reportHandler.GetAllSchedules)
	protected.Post("/schedules", reportHandler.CreateSchedule)
	protected.Delete("/schedules/:id", reportHandler.DeleteSchedule)
	protected.Get("/schedules/:id/reports", reportHandler.GetReportsBySchedule)
	protected.Get("/download", reportHandler.GetReportDownloadURL)
}
