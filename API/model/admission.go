package model

import "mysql/model/base"

type Admission struct {
	base.ModelBase
	StudentID    int    `json:"student_id" gorm:"column:student_id"`
	GenerationID int    `json:"generation_id" gorm:"column:generation_id"`
	ProgrammeID  int    `json:"programme_id" gorm:"column:programme_id"`
	FacultyID    int    `json:"faculty_id" gorm:"column:faculty_id"`
	MajorID      int    `json:"major_id" gorm:"column:major_id"`
	ShiftID      int    `json:"shift_id" gorm:"column:shift_id"`
	Date         string `json:"date" gorm:"column:date"`
	Description  string `json:"description" gorm:"column:description"`
	Active       bool   `json:"active" gorm:"column:active"`
	Year         int    `json:"year" gorm:"column:year"`
}

func (AcademicStream) TableName() string {
	return "admissions"
}
