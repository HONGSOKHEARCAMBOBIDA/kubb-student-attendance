package response

import "mysql/model/base"

type Admission struct {
	base.ModelBase
	StudentID      int    `json:"student_id" gorm:"column:student_id"`
	NameKH         string `json:"name_kh" gorm:"column:name_kh"`
	NameEN         string `json:"name_en" gorm:"column:name_en"`
	Gender         int    `json:"gender" gorm:"column:gender"`
	Code           string `json:"code" gorm:"column:code"`
	GenerationName string `json:"generation_name" gorm:"column:generation_name"`
	ProgrammeName  string `json:"programme_name" gorm:"column:programme_name"`
	FacultyName    string `json:"faculty_name" gorm:"column:faculty_name"`
	MajorName      string `json:"major_name" gorm:"column:major_name"`
	ShiftName      string `json:"shift_name" gorm:"column:shift_name"`
	Year           int    `json:"year" gorm:"column:year"`
}
