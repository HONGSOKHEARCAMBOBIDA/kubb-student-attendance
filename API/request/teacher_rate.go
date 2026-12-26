package request

import "mysql/model"

type TeacherRate struct {
	UserID        int64              `gorm:"not null;index:idx_teacher_rates_user" json:"user_id"`
	HourlyRate    float64            `gorm:"type:decimal(12,2);not null;default:0.00" json:"hourly_rate"`
	SubjectID     int64              `gorm:"not null;index:idx_class_schedule_subject" json:"subject_id"`
	DayOfWeek     int8               `gorm:"not null" json:"day_of_week"`
	ScheduleDate  string             `gorm:"column:schedule_date" json:"schedule_date"`
	StartTime     string             `gorm:"type:time" json:"start_time"`
	EndTime       string             `gorm:"type:time" json:"end_time"`
	TotalSession  int                `gorm:"column:total_session" json:"total_session"`
	DurationType  model.DurationType `json:"duration_type" gorm:"column:duration_type"`
	DurationValue float64            `json:"duration_value" gorm:"column:duration_value"`
	TotalStudent  int                `json:"total_student" gorm:"column:total_student"`
	Room          string             `json:"room" gorm:"column:room"`
	IsMission     bool               `json:"is_mission" gorm:"column:is_mission"`
}
