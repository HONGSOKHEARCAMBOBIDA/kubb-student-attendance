package response

import (
	"mysql/model/base"
)

type UserResponse struct {
	base.ModelBase
	NameKH             string `json:"name_kh" gorm:"column:name_kh"`
	NameEN             string `json:"name_en" gorm:"column:name_en"`
	Gender             int    `json:"gender" gorm:"column:gender"`
	Code               string `json:"code" gorm:"column:code"`
	Status             string `json:"status"`
	UserClassID        int    `josn:"user_class_id" gorm:"column:user_class_id"`
	UserClassFeeStatus string `json:"fee_status" gorm:"column:fee_status"`
	ExamIn             bool   `gorm:"type:tinyint;default:null" json:"exam_in"`
	ExamOut            bool   `gorm:"type:tinyint;default:null" json:"exam_out"`
	ExamInDate         string `gorm:"type:tinyint;default:null" json:"exam_in_date"`
	ExamOutDate        string `gorm:"type:tinyint;default:null" json:"exam_out_date"`
	StatusChangedAt    string `json:"status_changed_at" gorm:"column:status_changed_at"`
	Note               string `json:"note" gorm:"column:note"`
	StudentCateogry    string `json:"student_category" gorm:"column:student_category"`
}

type UserCount struct {
	Total int `json:"total"`
}

type UserApprove struct {
	ID       int    `json:"id"`
	UserName string `json:"user_name"`
}

type StudentWithClass struct {
	UserResponse
	ClassID int `gorm:"column:class_id"`
}
