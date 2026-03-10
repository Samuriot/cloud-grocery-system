package handlers

import (
	"4910/api/models"
	"4910/api/services"

	"github.com/gofiber/fiber/v2"
)

// ReportHandler handles HTTP requests for report schedules and reports.
type ReportHandler struct {
	service *services.ReportService
}

// NewReportHandler creates a new report handler.
func NewReportHandler(service *services.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

// GetAllSchedules handles GET /api/reports/schedules
func (h *ReportHandler) GetAllSchedules(c *fiber.Ctx) error {
	ctx := c.Context()
	schedules, err := h.service.GetAllSchedules(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to retrieve schedules"})
	}
	if schedules == nil {
		return c.JSON([]models.ReportSchedule{})
	}
	return c.JSON(schedules)
}

// CreateSchedule handles POST /api/reports/schedules
func (h *ReportHandler) CreateSchedule(c *fiber.Ctx) error {
	ctx := c.Context()

	var req struct {
		Name           string `json:"name"`
		LookbackWindow string `json:"lookback_window"`
		Frequency      string `json:"frequency"`
		FilterType     string `json:"filter_type"`
		FilterValue    string `json:"filter_value"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	schedule, err := h.service.CreateSchedule(ctx,
		req.Name, req.LookbackWindow, req.Frequency,
		req.FilterType, req.FilterValue)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(schedule)
}

// DeleteSchedule handles DELETE /api/reports/schedules/:id
func (h *ReportHandler) DeleteSchedule(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Schedule ID is required"})
	}
	if err := h.service.DeleteSchedule(ctx, id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// GetReportsBySchedule handles GET /api/reports/schedules/:id/reports
func (h *ReportHandler) GetReportsBySchedule(c *fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")
	if id == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Schedule ID is required"})
	}
	reports, err := h.service.GetReportsBySchedule(ctx, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to retrieve reports"})
	}
	if reports == nil {
		return c.JSON([]models.Report{})
	}
	return c.JSON(reports)
}

// GetReportDownloadURL handles GET /api/reports/download
func (h *ReportHandler) GetReportDownloadURL(c *fiber.Ctx) error {
	ctx := c.Context()
	s3Key := c.Query("key")
	if s3Key == "" {
		return c.Status(400).JSON(fiber.Map{"error": "key query parameter is required"})
	}
	url, err := h.service.GetReportDownloadURL(ctx, s3Key)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate download URL"})
	}
	return c.JSON(fiber.Map{"url": url})
}
