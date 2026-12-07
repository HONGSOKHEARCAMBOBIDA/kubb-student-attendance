package request

import "mysql/model"

type UserClass struct {
	ClassID int64     `gorm:"column:class_id;not null" json:"class_id"`
	UserIDs []UserIDs `json:"user_id"`
}

type UserIDs struct {
	UserID int64 `gorm:"column:user_id;not null" json:"user_id"`
}

type UserClassUpdateStatus struct {
	Status model.UserClassStatus `json:"status"`
	Note   string                `json:"note"`
}

type UserClassRequest struct {
	StudentID int `json:"student_id"`
}
