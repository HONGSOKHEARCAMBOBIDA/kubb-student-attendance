package request

type FeeRequestCreate struct {
	MajorID        int    `json:"major_id"`
	GenerationID   int    `json:"generation_id" gorm:"column:generation_id"`
	ProgrammeID    int    `json:"programme_id" gorm:"column:programme_id"`
	StudentID      int    `json:"student_id"`
	SchgolarshipID *int   `json:"scholarship_id" gorm:"column:scholarship_id"`
	MajorPriceID   int    `json:"major_price_id"`
	FeeScheduleID  int    `json:"fee_schedule_id"`
	Date           string `json:"date"`
	Year           int    `json:"year"`
	Term           int    `json:"term"`
	ShiftID        int    `json:"shift_iD"`
}
