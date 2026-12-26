package response

import "mysql/model"

// ClassScheduleResponse is a class_schedule row joined with subject, so the
// table can show the subject code/name without a second round trip.
type ClassScheduleResponse struct {
	ID            int64              `json:"id"`
	ClassID       int64              `json:"class_id"`
	SubjectID     int64              `json:"subject_id"`
	SubjectCode   string             `json:"subject_code"`
	SubjectName   string             `json:"subject_name_kh"`
	DayOfWeek     int8               `json:"day_of_week"`
	TotalSession  int                `json:"total_session"`
	DurationType  model.DurationType `json:"duration_type" gorm:"column:duration_type"`
	DurationValue float64            `json:"duration_value" gorm:"column:duration_value"`
	ScheduleDate  string             `json:"schedule_date"`
	StartTime     string             `gorm:"type:time" json:"start_time"`
	EndTime       string             `gorm:"type:time" json:"end_time"`
	IsActive      bool               `json:"is_active"`
	TeacherID     int                `json:"teacher_id"`
	NameKh        string             `json:"name_kh"`
	NameEn        string             `json:"name_en"`
	HourlyRate    float64            `gorm:"type:decimal(12,2);not null;default:0.00" json:"hourly_rate"`
	CreatedBy     string             `json:"created_by"`
	TotalStudent  int                `json:"total_student" gorm:"column:total_student"`
	Room          string             `json:"room" gorm:"column:room"`
	IsMission     bool               `json:"is_mission" gorm:"column:is_mission"`
}

// SubjectOption is the trimmed-down shape used to populate the "add
// schedule" subject select — only subjects valid for a given
// class/major/year/semester combination.
type SubjectOption struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	NameKh string `json:"name_kh"`
	NameEn string `json:"name_en"`
}
