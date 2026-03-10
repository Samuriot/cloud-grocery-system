package models

// ReportSchedule represents a recurring report configuration.
type ReportSchedule struct {
	ScheduleID     string `json:"schedule_id" dynamodbav:"ScheduleID"`
	Name           string `json:"name" dynamodbav:"Name"`
	LookbackWindow string `json:"lookback_window" dynamodbav:"LookbackWindow"` // hour, day, week
	Frequency      string `json:"frequency" dynamodbav:"Frequency"`             // minute, hour, day
	FilterType     string `json:"filter_type" dynamodbav:"FilterType"`           // store, category
	FilterValue    string `json:"filter_value" dynamodbav:"FilterValue"`
	Status         string `json:"status" dynamodbav:"Status"`     // active, stopped
	CreatedAt      int64  `json:"created_at" dynamodbav:"CreatedAt"`
	LastRunAt      int64  `json:"last_run_at" dynamodbav:"LastRunAt"`
}

// Report represents metadata for a single generated CSV report.
type Report struct {
	ScheduleID    string `json:"schedule_id" dynamodbav:"ScheduleID"`
	ReportID      string `json:"report_id" dynamodbav:"ReportID"`
	S3Key         string `json:"s3_key" dynamodbav:"S3Key"`
	GeneratedAt   int64  `json:"generated_at" dynamodbav:"GeneratedAt"`
	LookbackStart int64  `json:"lookback_start" dynamodbav:"LookbackStart"`
	LookbackEnd   int64  `json:"lookback_end" dynamodbav:"LookbackEnd"`
	RecordCount   int    `json:"record_count" dynamodbav:"RecordCount"`
}
