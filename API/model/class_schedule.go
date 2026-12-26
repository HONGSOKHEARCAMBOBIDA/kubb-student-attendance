package model

import "mysql/model/base"

type DurationType string

const (
	DurationTypeSESSION DiscountType = "SESSION"
	DurationTypeHOUR    DurationType = "HOUR"
)

type ClassSchedule struct {
	base.ModelBase
	ClassID       int64        `gorm:"not null;index:idx_class_schedule_class" json:"class_id"`
	SubjectID     int64        `gorm:"not null;index:idx_class_schedule_subject" json:"subject_id"`
	DayOfWeek     int8         `gorm:"not null" json:"day_of_week"`
	ScheduleDate  string       `gorm:"column:schedule_date" json:"schedule_date"`
	StartTime     string       `gorm:"type:time" json:"start_time"`
	EndTime       string       `gorm:"type:time" json:"end_time"`
	TotalSession  int          `gorm:"column:total_session" json:"total_session"`
	DurationType  DurationType `json:"duration_type" gorm:"column:duration_type"`
	DurationValue float64      `json:"duration_value" gorm:"column:duration_value"`
	IsActive      bool         `json:"is_active"`
	ClassDetailID int          `json:"class_detail_id" gorm:"column:class_detail_id"`
	TotalStudent  int          `json:"total_student" gorm:"column:total_student"`
	Room          string       `json:"room" gorm:"column:room"`
	IsMission     bool         `json:"is_mission" gorm:"column:is_mission"`
	Subject       Subject
}

func (ClassSchedule) TableName() string {
	return "class_schedule"
}
