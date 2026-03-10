package repository

import (
	"context"
	"fmt"
	"os"
	"time"

	"4910/api/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ReportRepository handles DynamoDB + S3 access for report schedules/reports.
type ReportRepository struct {
	dynamo         *dynamodb.Client
	s3Client       *s3.Client
	schedulesTable string
	reportsTable   string
	reportsBucket  string
}

// NewReportRepository creates a new report repository.
func NewReportRepository(dynamo *dynamodb.Client, s3Client *s3.Client) *ReportRepository {
	bucket := os.Getenv("REPORTS_BUCKET")
	if bucket == "" {
		bucket = "grocery-reports"
	}
	return &ReportRepository{
		dynamo:         dynamo,
		s3Client:       s3Client,
		schedulesTable: "ReportSchedules",
		reportsTable:   "Reports",
		reportsBucket:  bucket,
	}
}

// ---------- Schedules ----------

// GetAllSchedules returns all report schedules.
func (r *ReportRepository) GetAllSchedules(ctx context.Context) ([]models.ReportSchedule, error) {
	out, err := r.dynamo.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.schedulesTable),
	})
	if err != nil {
		return nil, fmt.Errorf("scan schedules: %w", err)
	}

	var schedules []models.ReportSchedule
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &schedules); err != nil {
		return nil, fmt.Errorf("unmarshal schedules: %w", err)
	}
	return schedules, nil
}

// CreateSchedule writes a new schedule to DynamoDB.
func (r *ReportRepository) CreateSchedule(ctx context.Context, s models.ReportSchedule) error {
	av, err := attributevalue.MarshalMap(s)
	if err != nil {
		return fmt.Errorf("marshal schedule: %w", err)
	}
	_, err = r.dynamo.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.schedulesTable),
		Item:      av,
	})
	return err
}

// DeleteSchedule removes a schedule and all its reports.
func (r *ReportRepository) DeleteSchedule(ctx context.Context, scheduleID string) error {
	// Delete the schedule itself
	_, err := r.dynamo.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.schedulesTable),
		Key: map[string]types.AttributeValue{
			"ScheduleID": &types.AttributeValueMemberS{Value: scheduleID},
		},
	})
	if err != nil {
		return fmt.Errorf("delete schedule: %w", err)
	}

	// Delete associated reports
	reports, err := r.GetReportsBySchedule(ctx, scheduleID)
	if err != nil {
		return nil // schedule deleted, best-effort on reports
	}
	for _, rpt := range reports {
		// Delete S3 object
		_, _ = r.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(r.reportsBucket),
			Key:    aws.String(rpt.S3Key),
		})
		// Delete DynamoDB item
		_, _ = r.dynamo.DeleteItem(ctx, &dynamodb.DeleteItemInput{
			TableName: aws.String(r.reportsTable),
			Key: map[string]types.AttributeValue{
				"ScheduleID": &types.AttributeValueMemberS{Value: scheduleID},
				"ReportID":   &types.AttributeValueMemberS{Value: rpt.ReportID},
			},
		})
	}
	return nil
}

// ---------- Reports ----------

// GetReportsBySchedule returns all reports for a schedule, newest first.
func (r *ReportRepository) GetReportsBySchedule(ctx context.Context, scheduleID string) ([]models.Report, error) {
	out, err := r.dynamo.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.reportsTable),
		KeyConditionExpression: aws.String("ScheduleID = :sid"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":sid": &types.AttributeValueMemberS{Value: scheduleID},
		},
		ScanIndexForward: aws.Bool(false),
	})
	if err != nil {
		return nil, fmt.Errorf("query reports: %w", err)
	}

	var reports []models.Report
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &reports); err != nil {
		return nil, fmt.Errorf("unmarshal reports: %w", err)
	}
	return reports, nil
}

// GetReportDownloadURL generates a pre-signed S3 GET URL for the report CSV.
func (r *ReportRepository) GetReportDownloadURL(ctx context.Context, s3Key string) (string, error) {
	presignClient := s3.NewPresignClient(r.s3Client)
	req, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.reportsBucket),
		Key:    aws.String(s3Key),
	}, s3.WithPresignExpires(15*time.Minute))
	if err != nil {
		return "", fmt.Errorf("presign: %w", err)
	}
	return req.URL, nil
}
