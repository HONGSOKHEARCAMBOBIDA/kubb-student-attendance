package model

import "mysql/model/base"

type UserClassStatus string

const (
	UserClassStatusSTUDY           UserClassStatus = "STUDY"
	UserClassStatusSUSPEND         UserClassStatus = "SUSPEND"
	UserClassStatusTRANSFER        UserClassStatus = "TRANSFER"
	UserClassStatusDROPPED         UserClassStatus = "DROPPED"
	UserClassStatusEXAMBANNED      UserClassStatus = "EXAM_BANNED"
	UserClassStatusWAITINGNEXTTERM UserClassStatus = "WAITING_NEXT_TERM"
)

type FeeStatusUserClass string

const (
	FeeStatusUserClassNONE    FeeStatusUserClass = "NONE"
	FeeStatusUserClassACTIVE  FeeStatusUserClass = "ACTIVE"
	FeeStatusUserClassDELETED FeeStatusUserClass = "DELETED"
)

type UserClass struct {
	base.ModelBase
	UserID          int64              `gorm:"column:user_id;not null" json:"user_id"`
	ClassID         int64              `gorm:"column:class_id;not null" json:"class_id"`
	IsActive        bool               `gorm:"column:is_active;not null;default:true" json:"is_active"`
	Status          UserClassStatus    `json:"status"`
	FeeStatus       FeeStatusUserClass `json:"fee_status"`
	ExamIn          bool               `gorm:"type:tinyint;default:null" json:"exam_in"`
	ExamOut         bool               `gorm:"type:tinyint;default:null" json:"exam_out"`
	ExamInDate      string             `gorm:"type:tinyint;default:null" json:"exam_in_date"`
	ExamOutDate     string             `gorm:"type:tinyint;default:null" json:"exam_out_date"`
	ExamPlatformID  int                `json:"exam_platform_id" gorm:"column:exam_platform_id"`
	StatusChangedAt *string            `json:"status_changed_at" gorm:"column:status_changed_at"`
	Note            string             `json:"note" gorm:"column:note"`
	Class           Class
}

func (UserClass) TableName() string {
	return "user_class"
}
