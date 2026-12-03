package response

import "mysql/model/base"

type ScoreResponse struct {
	base.ModelBase
	UserID         int    `json:"user_id"`
	NameKH         string `json:"name_kh" gorm:"column:name_kh"`
	NameEN         string `json:"name_en" gorm:"column:name_en"`
	Code           string `json:"code" gorm:"column:code"`
	Gender         int    `json:"gender"`
	ClassID        int    `json:"class_id" gorm:"column:class_id"`
	ClassName      string `json:"class_name"`
	ProgrammeID    int64  `gorm:"column:programme_id;not null"`
	ProgrammeName  string `gorm:"column:programme_name;not null"`
	GenerationID   int64  `gorm:"column:generation_id;not null"`
	GenerationName string `gorm:"column:generation_name;not null"`
	MajorID        int    `gorm:"column:major_id;not null"`
	MajorName      string `gorm:"column:major_name;not null"`
	SubjectID      int64  `gorm:"column:subject_id;not null"`
	SubjectName    string `gorm:"column:subject_name;not null"`
	YearName       int    `json:"year" gorm:"column:year"`
	Semester       int    `json:"semester"`

	Attendance float64 `json:"attendance"`
	Research   float64 `json:"research"`
	Midterm    float64 `json:"midterm"`
	Final      float64 `json:"final"`
	Total      float64 `json:"total"`
	Rank       int     `json:"rank"`
}

type ScoreDetailResponse struct {
	ID                 int     `json:"id"`
	ScoreID            int     `json:"score_id"`
	GradeComponentID   int     `json:"grade_component_id"`
	GradeComponentName string  `json:"grade_component_Name"`
	Score              float64 `json:"score" gorm:"column:score"`
}

type ScoreReportRow struct {
	UserID    int                `json:"user_id"`
	NameKH    string             `json:"name_kh" gorm:"column:name_kh"`
	NameEN    string             `json:"name_en" gorm:"column:name_en"`
	Code      string             `json:"code" gorm:"column:code"`
	Gender    int                `json:"gender" gorm:"column:gender"`
	ClassID   int                `json:"class_id" gorm:"column:class_id"`
	ClassName string             `json:"class_name" gorm:"columnclass_name"`
	Subjects  map[string]float64 `json:"subjects"`
}

type ScoreTableRow struct {
	base.ModelBase
	UserID int    `json:"user_id"`
	NameKH string `json:"name_kh" gorm:"column:name_kh"`
	NameEN string `json:"name_en" gorm:"column:name_en"`
	Code   string `json:"code" gorm:"column:code"`
	Gender int    `json:"gender"`
}

type SubjectOptionRaw struct {
	SubjectID   int     `json:"subject_id"`
	SubjectName string  `json:"subject_name"`
	TotalScore  float64 `json:"total_score"`
}

type ScoreRes struct {
	ClassID         int64             `gorm:"column:class_id;not null"`
	MajorName       string            `json:"major_name" gorm:"column:major_name"`
	GenerationName  string            `json:"generation_name" gorm:"column:generation_name"`
	ProgrammeName   string            `json:"programme_name" gorm:"column:programme_name"`
	Year            uint8             `json:"year" gorm:"column:year"`
	Semester        uint8             `json:"semester" gorm:"column:semester"`
	ScoreResSubject []ScoreResSubject `json:"subjects"`
}

type ScoreResSubject struct {
	SubjectName string  `json:"subject_name"`
	TotalScore  float64 `json:"total_score"`
}
