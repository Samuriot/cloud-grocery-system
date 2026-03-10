package services

import (
	"context"
	"fmt"
	"time"

	"4910/api/models"
	"4910/api/repository"

	"github.com/google/uuid"
)

// ReportService handles business logic for report schedules and reports.
type ReportService struct {
	repo *repository.ReportRepository
}

// NewReportService creates a new report service.
func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

// GetAllSchedules retrieves all report schedules.
func (s *ReportService) GetAllSchedules(ctx context.Context) ([]models.ReportSchedule, error) {
	schedules, err := s.repo.GetAllSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("get schedules: %w", err)
	}
	return schedules, nil
}

// CreateSchedule validates inputs and creates a new report schedule.
func (s *ReportService) CreateSchedule(ctx context.Context, name, lookbackWindow, frequency, filterType, filterValue string) (*models.ReportSchedule, error) {
	// Validate lookback window
	validLookbacks := map[string]bool{"hour": true, "day": true, "week": true}
	if !validLookbacks[lookbackWindow] {
		return nil, fmt.Errorf("invalid lookback_window: must be hour, day, or week")
	}

	// Validate frequency
	validFreqs := map[string]bool{"minute": true, "hour": true, "day": true}
	if !validFreqs[frequency] {
		return nil, fmt.Errorf("invalid frequency: must be minute, hour, or day")
	}

	// Validate filter type
	validFilters := map[string]bool{"store": true, "category": true}
	if !validFilters[filterType] {
		return nil, fmt.Errorf("invalid filter_type: must be store or category")
	}

	if filterValue == "" {
		return nil, fmt.Errorf("filter_value is required")
	}

	schedule := models.ReportSchedule{
		ScheduleID:     uuid.New().String(),
		Name:           name,
		LookbackWindow: lookbackWindow,
		Frequency:      frequency,
		FilterType:     filterType,
		FilterValue:    filterValue,
		Status:         "active",
		CreatedAt:      time.Now().Unix(),
		LastRunAt:      0,
	}

	if err := s.repo.CreateSchedule(ctx, schedule); err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}
	return &schedule, nil
}

// DeleteSchedule removes a schedule and its generated reports.
func (s *ReportService) DeleteSchedule(ctx context.Context, scheduleID string) error {
	if scheduleID == "" {
		return fmt.Errorf("schedule ID cannot be empty")
	}
	return s.repo.DeleteSchedule(ctx, scheduleID)
}

// GetReportsBySchedule returns all reports for a given schedule.
func (s *ReportService) GetReportsBySchedule(ctx context.Context, scheduleID string) ([]models.Report, error) {
	if scheduleID == "" {
		return nil, fmt.Errorf("schedule ID cannot be empty")
	}
	return s.repo.GetReportsBySchedule(ctx, scheduleID)
}

// GetReportDownloadURL returns a pre-signed S3 URL for downloading a report CSV.
func (s *ReportService) GetReportDownloadURL(ctx context.Context, s3Key string) (string, error) {
	if s3Key == "" {
		return "", fmt.Errorf("s3_key cannot be empty")
	}
	return s.repo.GetReportDownloadURL(ctx, s3Key)
}
