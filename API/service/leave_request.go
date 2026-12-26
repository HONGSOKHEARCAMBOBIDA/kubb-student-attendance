package service

import (
	"context"
	"errors"
	"fmt"
	"mysql/config"
	"mysql/constant/apperror"
	"mysql/helper"
	"mysql/model"
	"mysql/request"
	"mysql/response"
	"mysql/utils"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LeaveRequestService interface {
	CreateLeaveRequest(ctx context.Context, id int, input request.LeaveRequestCreate) error
	UpdateLeaveRequest(ctx context.Context, id int, userID int, input request.LeaveRequestUpdate) error
	DeleteLeaveRequest(ctx context.Context, id int) error
	GetLeaveRequest(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.LeaveRequestResponse, *model.PaginationMetadata, error)
	VerifyLeaveRequest(ctx context.Context, id int, verifyBy int) error
	GetNotPermissionLeave(ctx context.Context, pf request.Pagination, filter map[string]string, subjectID int) ([]response.NotPermissionLeave, *model.PaginationMetadata, error)
	AddNotPermission(ctx context.Context, input request.NotPermissionLeaveRequest) error
	CountLeave(ctx context.Context, id int) (int, error)
	RollBackLeaveRequest(ctx context.Context, id int) error
	GetStudentForInsertAttendance(ctx context.Context, pf request.Pagination, filter map[string]string) ([]response.NotPermissionLeave, *model.PaginationMetadata, error)
}

type leaveRequestService struct {
	db *gorm.DB
}

func NewLeaveRequestService() LeaveRequestService {
	return &leaveRequestService{
		db: config.DB,
	}
}

func applyAccessFilterLeaveRequest(query *gorm.DB, db *gorm.DB, role model.Role, user model.User) *gorm.DB {
	if role.Level > 1 && role.Level < 7 {
		return query
		// var classIDs []int
		// db.Model(&model.UserClass{}).Where("user_id =?", user.ID).Pluck("class_id", &classIDs)
		// if len(classIDs) == 0 {
		// 	return query.Where("1 = 0")
		// }
		// return query.Where("l.class_id IN ?", classIDs)

	} else if role.Level <= 1 {
		return query.Where("l.user_id =?", user.ID)
	} else if role.Level >= 7 {
		return query
	}

	return query
}

func (s *leaveRequestService) CountLeave(ctx context.Context, id int) (int, error) {
	var total int
	var user model.User

	if err := s.db.WithContext(ctx).
		Preload("Role").
		First(&user, id).Error; err != nil {
		return 0, err
	}

	base := func() *gorm.DB {
		return s.db.WithContext(ctx).
			Table("leave_request l")
	}

	applyFilter := func(tx *gorm.DB) *gorm.DB {
		tx = tx.Where("l.status = ?", model.LeaveStatusPending)
		return tx
	}

	query := applyFilter(base()).
		Select("COUNT(l.id)")

	query = applyAccessFilterLeaveRequest(query, s.db, user.Role, user)

	if err := query.Scan(&total).Error; err != nil {
		return 0, err
	}

	return total, nil
}

func (s *leaveRequestService) GetLeaveRequest(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.LeaveRequestResponse, *model.PaginationMetadata, error) {
	var data []response.LeaveRequestResponse
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Role").First(&user, id).Error; err != nil {
		return nil, nil, err
	}
	helper.NormalizePagination(&pf)
	var total int64

	base := func() *gorm.DB {
		return s.db.WithContext(ctx).
			Table("leave_request l").
			Joins("LEFT JOIN user u ON u.id = l.user_id").
			Joins("LEFT JOIN class c ON c.id = l.class_id").
			Joins("LEFT JOIN leave_deduct_type ld ON ld.id = l.deduct_type_id").
			Joins("LEFT JOIN user ua ON ua.id = l.approve_by").
			Joins("LEFT JOIN subject s ON s.id = l.subject_id")
	}

	applyFilters := func(tx *gorm.DB) *gorm.DB {

		if v, ok := filter["name"]; ok && v != "" {
			tx = tx.Where("u.name_kh LIKE ?", "%"+v+"%")
		}

		if v, ok := filter["class_id"]; ok && v != "" {
			tx = tx.Where("l.class_id = ?", v)
		}

		if v, ok := filter["programme_id"]; ok && v != "" {
			tx = tx.Where("c.programme_id = ?", v)
		}

		if v, ok := filter["generation_id"]; ok && v != "" {
			tx = tx.Where("c.generation_id = ?", v)
		}

		if v, ok := filter["major_id"]; ok && v != "" {
			tx = tx.Where("c.major_id = ?", v)
		}

		if v, ok := filter["shift_id"]; ok && v != "" {
			tx = tx.Where("c.shift_id = ?", v)
		}

		if v, ok := filter["year"]; ok && v != "" {
			tx = tx.Where("c.year = ?", v)
		}

		if v, ok := filter["semester"]; ok && v != "" {
			tx = tx.Where("c.semester = ?", v)
		}

		if v, ok := filter["subject_id"]; ok && v != "" {
			tx = tx.Where("l.subject_id = ?", v)
		}

		if v, ok := filter["status"]; ok && v != "" {
			tx = tx.Where("l.status = ?", v)
		}

		if v, ok := filter["start_date"]; ok && v != "" {
			tx = tx.Where("l.start_date >= ?", v)
		}

		if v, ok := filter["end_date"]; ok && v != "" {
			tx = tx.Where("l.end_date <= ?", v)
		}

		return tx
	}

	if err := applyFilters(base()).Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("count product: %w", err)
	}

	if total == 0 {
		return []response.LeaveRequestResponse{}, helper.BuildPaginationMeta(pf, total), nil
	}

	offset := (pf.Page - 1) * pf.PageSize
	query := applyFilters(base()).Table("leave_request l").
		Select(`
		l.id AS id,
		u.id AS user_id,
		u.gender AS gender,
		u.name_kh AS user_name_kh,
		u.name_en AS user_name_en,
		u.code AS user_code,
		c.name AS class_name,
		c.id AS class_id,
		l.start_date AS start_date,
		l.end_date AS end_date,
		l.back_to_work_date AS back_to_work_date,
		l.total_day AS total_day,
		ld.id AS deduct_type_id,
		ld.code AS deduct_type_code,
		ld.name AS deduct_type_name,
		l.reason AS reason,
		l.status AS status,
		ua.id AS approve_by,
		ua.name_kh AS approve_by_name,
		l.approved_at AS approved_at,
		s.id AS subject_id,
		s.name_kh AS subject_name
	`)

	query = applyAccessFilterLeaveRequest(query, s.db, user.Role, user)
	if err := query.Offset(offset).Limit(pf.PageSize).Order("id DESC").Scan(&data).Error; err != nil {
		return nil, nil, fmt.Errorf("fetch class: %w", err)
	}

	for i := range data {
		data[i].StartDate = helper.FormatDate(data[i].StartDate)
		data[i].EndDate = helper.FormatDate(data[i].EndDate)
		data[i].BackToWorkDate = helper.FormatDate(data[i].BackToWorkDate)
		data[i].ApproveAt = helper.FormatDate(data[i].ApproveAt)
	}

	return data, helper.BuildPaginationMeta(pf, total), nil
}

func (s *leaveRequestService) CreateLeaveRequest(ctx context.Context, id int, input request.LeaveRequestCreate) error {

	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return err
	}

	var classSchedule model.ClassSchedule

	if err := s.db.WithContext(ctx).
		Preload("Subject").
		Where(
			"class_id  = ? AND subject_id = ? AND is_active = ? AND schedule_date = ?",
			input.ClassID,
			input.SubjectID,
			true,
			helper.CurrentDate(),
		).
		First(&classSchedule).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		return err
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newleave := model.LeaveRequest{
			UserID:          id,
			ClassID:         input.ClassID,
			ClassScheduleID: classSchedule.ID,
			SubjectID:       classSchedule.Subject.ID,
			StartDate:       input.StartDate,
			EndDate:         input.EndDate,
			BackToWorkDate:  input.BackToWorkDate,
			TotalDay:        input.TotalDay,
			DeductTypeID:    input.DeductTypeID,
			Reason:          input.Reason,
			Status:          model.LeaveStatusPending,
		}
		if err := tx.Create(&newleave).Error; err != nil {
			return err
		}
		return nil
	})
	return err

}

func (s *leaveRequestService) getApprovedLeaveSessionForLeave(ctx context.Context, userID int) (LeaveSession, error) {
	currentDate := helper.CurrentDate()

	var leaveRequest model.LeaveRequest
	err := s.db.WithContext(ctx).
		Preload("LeaveDeductType").
		Where("user_id = ? AND status = ? AND start_date <= ? AND end_date >= ?",
			userID, model.LeaveStatusApprove, currentDate, currentDate).Order("id ASC").
		First(&leaveRequest).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// no approved leave today -> normal full-day attendance flow
			return LeaveNone, nil
		}
		return LeaveNone, fmt.Errorf("failed to load leave request: %w", err)
	}

	deductCode := leaveRequest.LeaveDeductType.Code
	switch deductCode {
	case "FULL":
		return LeaveFull, nil
	case "HALF_AM":
		return LeaveMorning, nil
	case "HALF_PM":
		return LeaveEvening, nil
	default:
		return LeaveNone, fmt.Errorf("unknown leave deduct type code: %s", deductCode)
	}
}

func (s *leaveRequestService) AddNotPermission(ctx context.Context, input request.NotPermissionLeaveRequest) error {
	currentTime := helper.CurrentTime()
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	checkDate := input.CheckDate
	if checkDate == "" {
		checkDate = time.Now().Format("2006-01-02")
	}

	sessionOrder := []string{"session1", "session2", "session3", "session4", "session5"}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, n := range input.NotPermissionLeaveInput {
			var classSchedule model.ClassSchedule

			if err := tx.WithContext(ctx).
				Preload("Subject").
				Where(
					"class_id = ? AND is_active = ? AND subject_id =? AND schedule_date =?",
					n.ClassID,
					true,
					n.SubjectID,
					n.ScheduleDate,
				).
				First(&classSchedule).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
				return err
			}
			checkDate := helper.FormatDate(classSchedule.ScheduleDate)
			// guard against duplicate processing for the same user/date
			var count int64
			if err := tx.Model(&model.Attendance{}).
				Where("user_id = ? AND class_id = ? AND check_date = ? AND subject_id =?", n.UserID, n.ClassID, classSchedule.ScheduleDate, classSchedule.SubjectID).
				Count(&count).Error; err != nil {
				return apperror.New(apperror.CodeInternal, "failed to check existing attendance", nil)
			}
			if count > 0 {
				var shift model.Shift
				if err := s.db.WithContext(ctx).Where("id = ?", n.ShiftID).First(&shift).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return err
					}
					return err
				}

				leave, err := s.getApprovedLeaveSessionForLeave(ctx, n.UserID)
				if err != nil {
					return err
				}

				sessions, err := buildSessionV2(shift, leave, classSchedule.TotalSession)
				if err != nil {
					return err
				}

				txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
					var attendance model.Attendance
					err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
						Where("user_id = ? AND check_date = ? AND subject_id =?", n.UserID, classSchedule.ScheduleDate, classSchedule.SubjectID).First(&attendance).Error
					if err != nil {

					}
					var existingRecords []model.AttendanceRecord
					if err := tx.Where("attendance_id = ? AND status = ?", attendance.ID, model.StatusPresent).Order("id ASC").Find(&existingRecords).Error; err != nil {
						return fmt.Errorf("failed to load attendance :%w", err)
					}
					for _, sess := range sessions {
						var existing model.AttendanceRecord
						err := tx.Where("attendance_id =? AND type = ?", attendance.ID, sess.recordType).First(&existing).Error
						if err == nil {
							continue
						}
						record := model.AttendanceRecord{
							AttendanceID:    attendance.ID,
							UserID:          n.UserID,
							ClassID:         n.ClassID,
							ShiftID:         shift.ID,
							CheckTime:       &currentTime,
							Type:            sess.recordType,
							ClassScheduleID: classSchedule.ID,
							SubjectID:       int(classSchedule.SubjectID),
							Inzone:          false,
							Latitude:        "",
							Longitude:       "",
							Status:          model.StatusAbsence,
						}
						if err := tx.Create(&record).Error; err != nil {
							return fmt.Errorf("failed to created attendance record: %w", err)
						}
					}

					return nil
				})
				if txErr != nil {
					return txErr
				}

			} else {
				attendance := model.Attendance{
					UserID:          n.UserID,
					ClassID:         n.ClassID,
					ClassScheduleID: classSchedule.ID,
					SubjectID:       classSchedule.Subject.ID,
					CheckDate:       checkDate,
					Status:          "LEAVE NOT PERMISSION",
					LeaveRequestID:  nil,
					VerifyBy:        nil,
				}
				if err := tx.Create(&attendance).Error; err != nil {
					return apperror.New(apperror.CodeInternal, "failed to create attendance", nil)
				}
				total := classSchedule.TotalSession
				if total <= 0 || total > len(sessionOrder) {
					total = len(sessionOrder)
				}
				records := make([]model.AttendanceRecord, 0, total)
				for _, session := range sessionOrder[:total] {
					records = append(records, model.AttendanceRecord{
						AttendanceID:    attendance.ID,
						UserID:          n.UserID,
						ClassID:         n.ClassID,
						ShiftID:         n.ShiftID,
						Type:            session,
						ClassScheduleID: classSchedule.ID,
						SubjectID:       classSchedule.Subject.ID,
						Status:          model.StatusAbsence,
						Inzone:          false,
					})
				}
				if err := tx.Create(&records).Error; err != nil {
					return apperror.New(apperror.CodeInternal, "failed to create attendance records", nil)
				}

			}

		}
		return nil
	})

	return err
}

func (s *leaveRequestService) VerifyLeaveRequest(ctx context.Context, id int, verifyBy int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var leaveforupdte model.LeaveRequest
	if err := s.db.WithContext(ctx).Preload("LeaveDeductType").Preload("ClassSchedule").First(&leaveforupdte, id).Error; err != nil {
		return err
	}

	var user model.User
	if err := s.db.WithContext(ctx).Select("id").First(&user, verifyBy).Error; err != nil {
		return err
	}

	leaveSession, err := leaveSessionFromCode(leaveforupdte.LeaveDeductType.Code)
	if err != nil {
		return err
	}

	var class model.Class
	if err := s.db.WithContext(ctx).First(&class, leaveforupdte.ClassID).Error; err != nil {
		return err
	}

	var shift model.Shift
	if err := s.db.WithContext(ctx).Where("id = ?", class.ShiftID).First(&shift).Error; err != nil {
		return err
	}

	sessions, err := buildSessionForLeave(shift, leaveSession, leaveforupdte.ClassSchedule.TotalSession)
	if err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		updates := map[string]interface{}{
			"status":      model.LeaveStatusApprove,
			"approve_by":  verifyBy,
			"approved_at": now,
		}
		if err := tx.Model(&model.LeaveRequest{}).
			Where("id = ?", leaveforupdte.ID).
			Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to approve leave request: %w", err)
		}

		startDate, err := helper.ParseLeaveDate(leaveforupdte.StartDate)
		if err != nil {
			return err
		}

		endDate, err := helper.ParseLeaveDate(leaveforupdte.EndDate)
		if err != nil {
			return err
		}

		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
			checkDate := d.Format("2006-01-02")

			var attendance model.Attendance
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("user_id = ? AND check_date = ? AND subject_id = ?", leaveforupdte.UserID, checkDate, leaveforupdte.SubjectID).
				First(&attendance).Error

			switch {
			case err == nil:
				if err := tx.Model(&model.Attendance{}).Where("id = ?", attendance.ID).
					Update("leave_request_id", leaveforupdte.ID).Error; err != nil {
					return fmt.Errorf("failed to link attendance to leave: %w", err)
				}
			case errors.Is(err, gorm.ErrRecordNotFound):
				leaveID := leaveforupdte.ID
				checkDate := helper.FormatDate(leaveforupdte.ClassSchedule.ScheduleDate)
				attendance = model.Attendance{
					UserID:          leaveforupdte.UserID,
					ClassID:         leaveforupdte.ClassID,
					ClassScheduleID: leaveforupdte.ClassScheduleID,
					SubjectID:       leaveforupdte.SubjectID,
					CheckDate:       checkDate,
					Status:          "LEAVE",
					LeaveRequestID:  &leaveID,
				}
				if err := tx.Create(&attendance).Error; err != nil {
					return fmt.Errorf("failed to create attendance: %w", err)
				}
			default:
				return fmt.Errorf("failed to load attendance: %w", err)
			}

			for _, sess := range sessions {
				var existing model.AttendanceRecord
				err := tx.Where("attendance_id = ? AND type = ?", attendance.ID, sess.recordType).
					First(&existing).Error
				if err == nil {
					continue // real record already covers this session
				}
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("failed to check attendance record: %w", err)
				}

				record := model.AttendanceRecord{
					AttendanceID:    attendance.ID,
					UserID:          leaveforupdte.UserID,
					ClassID:         leaveforupdte.ClassID,
					ShiftID:         shift.ID,
					CheckTime:       nil,
					Type:            sess.recordType,
					ClassScheduleID: leaveforupdte.ClassScheduleID,
					SubjectID:       leaveforupdte.SubjectID,
					Inzone:          false,
					Status:          model.StatusPermission,
					LeaveRequestID:  &leaveforupdte.ID,
				}
				if err := tx.Create(&record).Error; err != nil {
					return fmt.Errorf("failed to create leave attendance record: %w", err)
				}

			}
		}
		return nil
	})
}

// derives which sessions are covered, straight from the leave request's own deduct type
func leaveSessionFromCode(code string) (helper.LeaveSession, error) {
	switch code {
	case "FULL":
		return helper.LeaveFull, nil
	case "HALF_AM":
		return helper.LeaveMorning, nil
	case "HALF_PM":
		return helper.LeaveEvening, nil
	default:
		return helper.LeaveNone, fmt.Errorf("unknown leave deduct type code: %s", code)
	}
}

func buildSessionForLeave(shift model.Shift, leave helper.LeaveSession, totalSession int) ([]sessionConfig, error) {
	all := []sessionConfig{
		{scheduledTime: shift.Session1, recordType: model.AttendanceSession1},
		{scheduledTime: shift.Session2, recordType: model.AttendanceSession2},
		{scheduledTime: shift.Session3, recordType: model.AttendanceSession3},
		{scheduledTime: shift.Session4, recordType: model.AttendanceSession4},
		{scheduledTime: shift.Session5, recordType: model.AttendanceSession5},
	}
	var from, to int
	switch leave {
	case helper.LeaveFull:
		from, to = 0, 5
	case helper.LeaveMorning:
		from, to = 0, 3
	case helper.LeaveEvening:
		from, to = 3, 5
	default:
		return nil, errors.New("no approved leave sessions to record")
	}
	to = min(to, totalSession)
	if from >= to {
		return nil, fmt.Errorf("leave does not cover any session (total_session=%d)", totalSession)
	}
	return all[from:to], nil
}

func (s *leaveRequestService) UpdateLeaveRequest(ctx context.Context, id int, userID int, input request.LeaveRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.LeaveRequest
		if err := tx.Where("id = ? AND status = ?", id, model.LeaveStatusPending).First(&data).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "classcurriculumn not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch classcurriculumn", nil)
		}
		data.ClassID = input.ClassID
		data.StartDate = input.StartDate
		data.EndDate = input.EndDate
		data.BackToWorkDate = input.BackToWorkDate
		data.TotalDay = input.TotalDay
		data.DeductTypeID = input.DeductTypeID
		data.Reason = input.Reason
		data.ApprovedAt = nil
		data.SubjectID = input.SubjectID
		if err := tx.Save(&data).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to update product", nil)
		}
		return nil
	})
	return err
}

func (s *leaveRequestService) DeleteLeaveRequest(ctx context.Context, id int) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.
			Where("id = ?", id).
			Delete(&model.LeaveRequest{})

		if result.Error != nil {
			return fmt.Errorf("failed to delete leave request: %w", result.Error)
		}

		if result.RowsAffected == 0 {
			return fmt.Errorf("leave request not found or has already been processed in payroll")
		}

		return nil
	})
}

func (s *leaveRequestService) GetNotPermissionLeave(ctx context.Context, pf request.Pagination, filter map[string]string, subjectID int) ([]response.NotPermissionLeave, *model.PaginationMetadata, error) {
	var data []response.NotPermissionLeave
	helper.NormalizePagination(&pf)
	var total int64
	checkDate := filter["check_date"]
	if checkDate == "" {
		checkDate = time.Now().Format("2006-01-02")
	}

	base := func() *gorm.DB {
		return s.db.WithContext(ctx).
			Table("user_class uc").
			Joins("INNER JOIN `user` u ON u.id = uc.user_id").
			Joins("INNER JOIN `class` c ON c.id = uc.class_id AND c.is_active = 1").
			Joins("LEFT JOIN major m ON m.id = c.major_id").
			Joins("LEFT JOIN shift sh ON sh.id = c.shift_id").
			Joins("LEFT JOIN generation g ON g.id = c.generation_id").
			Joins("LEFT JOIN programmes p ON p.id = c.programme_id").
			Joins("LEFT JOIN attendance a ON a.user_id = uc.user_id AND a.class_id = uc.class_id AND a.check_date = ? AND a.subject_id =?", checkDate, subjectID).
			Joins("LEFT JOIN (SELECT attendance_id, COUNT(*) AS cnt FROM attendance_record GROUP BY attendance_id) ad ON ad.attendance_id = a.id").
			Joins("LEFT JOIN class_schedule cs ON cs.class_id = uc.class_id AND cs.schedule_date = ? AND cs.subject_id =?", checkDate, subjectID).
			Joins("LEFT JOIN subject sb ON sb.id = cs.subject_id").
			Where("uc.is_active = ?", 1).
			Where("uc.status =?", model.UserClassStatusSTUDY).
			Where("COALESCE(ad.cnt, 0) < cs.total_session")
	}

	applyFilters := func(tx *gorm.DB) *gorm.DB {
		if v, ok := filter["name"]; ok && v != "" {
			tx = tx.Where("(u.name_kh LIKE ? OR u.name_en LIKE ?)", "%"+v+"%", "%"+v+"%")
		}
		if v, ok := filter["class_id"]; ok && v != "" {
			tx = tx.Where("uc.class_id = ?", v)
		}
		if v, ok := filter["major_id"]; ok && v != "" {
			tx = tx.Where("c.major_id = ?", v)
		}
		if v, ok := filter["shift_id"]; ok && v != "" {
			tx = tx.Where("c.shift_id = ?", v)
		}
		if v, ok := filter["generation_id"]; ok && v != "" {
			tx = tx.Where("c.generation_id = ?", v)
		}
		if v, ok := filter["programme_id"]; ok && v != "" {
			tx = tx.Where("c.programme_id = ?", v)
		}
		if v, ok := filter["year"]; ok && v != "" {
			tx = tx.Where("c.year = ?", v)
		}
		if v, ok := filter["semester"]; ok && v != "" {
			tx = tx.Where("c.semester = ?", v)
		}
		if v, ok := filter["subject_id"]; ok && v != "" {
			tx = tx.Where("cs.subject_id = ?", v)
		}
		// NOTE: no "check_date" branch here anymore — it's already baked into base()'s joins above.
		return tx
	}

	if err := applyFilters(base()).Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("count not-permission-leave: %w", err)
	}

	if total == 0 {
		return []response.NotPermissionLeave{}, helper.BuildPaginationMeta(pf, total), nil
	}

	offset := (pf.Page - 1) * pf.PageSize
	query := applyFilters(base()).
		Select(`
			u.id            AS user_id,
			u.gender        AS user_gender,
			u.name_kh       AS user_name_kh,
			u.name_en       AS user_name_en,
			u.code          AS user_code,
			c.id            AS class_id,
			c.name          AS class_name,
			c.major_id      AS major_id,
			m.name_kh          AS major_name,
			c.shift_id      AS shift_id,
			sh.name         AS shift_name,
			c.generation_id AS generation_id,
			g.name_kh          AS generation_name,
			c.year          AS year,
			c.semester      AS semester,
			c.` + "`group`" + `       AS ` + "`group`" + `,
			c.term          AS term,
			c.programme_id  AS programme_id,
			p.name          AS programme_name,
			sb.id AS subject_id,
			sb.name_kh AS subject_name
		`).
		Order("c.name, u.code").
		Limit(pf.PageSize).
		Offset(offset)

	if err := query.Scan(&data).Error; err != nil {
		return nil, nil, fmt.Errorf("query not-permission-leave: %w", err)
	}

	return data, helper.BuildPaginationMeta(pf, total), nil
}

func (s *leaveRequestService) RollBackLeaveRequest(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var leaveForUpdate model.LeaveRequest
	if err := s.db.WithContext(ctx).
		Preload("LeaveDeductType").
		Preload("ClassSchedule").
		First(&leaveForUpdate, id).Error; err != nil {
		return err
	}

	if leaveForUpdate.Status != model.LeaveStatusApprove {
		return fmt.Errorf("leave request %d is not approved, cannot roll back", id)
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"status":      model.LeaveStatusPending,
			"approve_by":  nil,
			"approved_at": nil,
		}
		if err := tx.Model(&model.LeaveRequest{}).
			Where("id = ?", leaveForUpdate.ID).
			Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to roll back leave request: %w", err)
		}

		if err := tx.
			Where("leave_request_id = ?", leaveForUpdate.ID).
			Delete(&model.AttendanceRecord{}).Error; err != nil {
			return fmt.Errorf("failed to delete attendance records: %w", err)
		}

		if err := tx.
			Where("leave_request_id = ?", leaveForUpdate.ID).
			Delete(&model.Attendance{}).Error; err != nil {
			return fmt.Errorf("failed to delete attendance: %w", err)
		}

		return nil
	})
}

func (s *leaveRequestService) GetStudentForInsertAttendance(ctx context.Context, pf request.Pagination, filter map[string]string) ([]response.NotPermissionLeave, *model.PaginationMetadata, error) {
	var data []response.NotPermissionLeave
	helper.NormalizePagination(&pf)
	var total int64
	checkDate := filter["check_date"]
	if checkDate == "" {
		checkDate = time.Now().Format("2006-01-02")
	}

	base := func() *gorm.DB {
		return s.db.WithContext(ctx).
			Table("user_class uc").
			Joins("INNER JOIN `user` u ON u.id = uc.user_id").
			Joins("INNER JOIN `class` c ON c.id = uc.class_id AND c.is_active = 1").
			Joins("LEFT JOIN major m ON m.id = c.major_id").
			Joins("LEFT JOIN shift sh ON sh.id = c.shift_id").
			Joins("LEFT JOIN generation g ON g.id = c.generation_id").
			Joins("LEFT JOIN programmes p ON p.id = c.programme_id").
			Joins("LEFT JOIN attendance a ON a.user_id = uc.user_id AND a.class_id = uc.class_id AND a.check_date = ?", checkDate).
			Joins("LEFT JOIN (SELECT attendance_id, COUNT(*) AS cnt FROM attendance_record GROUP BY attendance_id) ad ON ad.attendance_id = a.id").
			Joins("LEFT JOIN class_schedule cs ON cs.class_id = uc.class_id AND cs.schedule_date = ?", checkDate).
			Where("uc.is_active = ?", 1).
			Where("uc.status =?", model.UserClassStatusSTUDY).
			Where("COALESCE(ad.cnt, 0) < cs.total_session")
	}

	applyFilters := func(tx *gorm.DB) *gorm.DB {
		if v, ok := filter["name"]; ok && v != "" {
			tx = tx.Where("(u.name_kh LIKE ? OR u.name_en LIKE ?)", "%"+v+"%", "%"+v+"%")
		}
		if v, ok := filter["class_id"]; ok && v != "" {
			tx = tx.Where("uc.class_id = ?", v)
		}
		if v, ok := filter["major_id"]; ok && v != "" {
			tx = tx.Where("c.major_id = ?", v)
		}
		if v, ok := filter["shift_id"]; ok && v != "" {
			tx = tx.Where("c.shift_id = ?", v)
		}
		if v, ok := filter["generation_id"]; ok && v != "" {
			tx = tx.Where("c.generation_id = ?", v)
		}
		if v, ok := filter["programme_id"]; ok && v != "" {
			tx = tx.Where("c.programme_id = ?", v)
		}
		if v, ok := filter["year"]; ok && v != "" {
			tx = tx.Where("c.year = ?", v)
		}
		if v, ok := filter["semester"]; ok && v != "" {
			tx = tx.Where("c.semester = ?", v)
		}
		if v, ok := filter["subject_id"]; ok && v != "" {
			tx = tx.Where("cs.subject_id = ?", v)
		}
		// NOTE: no "check_date" branch here anymore — it's already baked into base()'s joins above.
		return tx
	}

	if err := applyFilters(base()).Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("count not-permission-leave: %w", err)
	}

	if total == 0 {
		return []response.NotPermissionLeave{}, helper.BuildPaginationMeta(pf, total), nil
	}

	offset := (pf.Page - 1) * pf.PageSize
	query := applyFilters(base()).
		Select(`
			u.id            AS user_id,
			u.gender        AS user_gender,
			u.name_kh       AS user_name_kh,
			u.name_en       AS user_name_en,
			u.code          AS user_code,
			c.id            AS class_id,
			c.name          AS class_name,
			c.major_id      AS major_id,
			m.name_kh          AS major_name,
			c.shift_id      AS shift_id,
			sh.name         AS shift_name,
			c.generation_id AS generation_id,
			g.name_kh          AS generation_name,
			c.year          AS year,
			c.semester      AS semester,
			c.` + "`group`" + `       AS ` + "`group`" + `,
			c.term          AS term,
			c.programme_id  AS programme_id,
			p.name          AS programme_name
		`).
		Order("c.name, u.code").
		Limit(pf.PageSize).
		Offset(offset)

	if err := query.Scan(&data).Error; err != nil {
		return nil, nil, fmt.Errorf("query not-permission-leave: %w", err)
	}

	return data, helper.BuildPaginationMeta(pf, total), nil
}
