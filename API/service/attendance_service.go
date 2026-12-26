package service

import (
	"context"
	"errors"
	"fmt"

	"sort"
	"strconv"
	"strings"

	// "html"
	"mysql/config"
	"mysql/helper"
	"mysql/model"
	"mysql/request"
	"mysql/utils"

	//"mysql/request"
	"mysql/response"
	// "mysql/utils"
	// "strconv"
	// "strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AttendanceService interface {
	UpdateAttendanceRecordStatus(ctx context.Context, recordID int, status string) error
	CreateAttendance(ctx context.Context, id int, input request.AttendanceRequestCreate) error
	//GetAttendance(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.AttendanceResponse, *model.PaginationMetadata, error)
	GetAttendanceDraft(ctx context.Context, id int) (response.AttendanceResponseDraft, error)
	GetAttendancePDF(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.AttendanceResponseGenerate, *model.PaginationMetadata, error)
	//DeleteAttendance(ctx context.Context, id int) error
	GetAttendanceReport(ctx context.Context, id int, filter map[string]string) (*response.AttendanceReportResponse, error)
	GetAttendance(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.AttendanceResponse, *model.PaginationMetadata, error)
}

type attendanceservice struct {
	db *gorm.DB
}

func NewAttendanceService() AttendanceService {
	return &attendanceservice{
		db: config.DB,
	}
}

type LeaveSession int

const (
	LeaveNone LeaveSession = iota
	LeaveFull
	LeaveMorning
	LeaveEvening
)

var checkTypeKubbLabel = map[string]string{
	model.AttendanceSession1: "ចូលរៀនSessionទី១",
	model.AttendanceSession2: "ចូលរៀនSessionទី២",
	model.AttendanceSession3: "ចូលរៀនSessionទី៣",
	model.AttendanceSession4: "ចូលរៀនSessionទី៤",
	model.AttendanceSession5: "ចូលរៀនSessionទី៥",
}

var recordTypeLabel = map[string]string{
	model.AttendanceSession1: "ចូលរៀនSessionទី១",
	model.AttendanceSession2: "ចូលរៀនSessionទី២",
	model.AttendanceSession3: "ចូលរៀនSessionទី៣",
	model.AttendanceSession4: "ចូលរៀនSessionទី៤",
	model.AttendanceSession5: "ចូលរៀនSessionទី៥",
}

type sessionConfig struct {
	scheduledTime string
	recordType    string
}

var ErrAllSessionsRecorded = errors.New("all attendance sessions for today have already been recorded")

func buildSessionV2(shift model.Shift, leave LeaveSession, totalSession int) ([]sessionConfig, error) {
	if leave == LeaveFull {
		return nil, errors.New("today is a full-day approved leave")
	}

	full := []sessionConfig{
		{scheduledTime: shift.Session1, recordType: model.AttendanceSession1},
		{scheduledTime: shift.Session2, recordType: model.AttendanceSession2},
		{scheduledTime: shift.Session3, recordType: model.AttendanceSession3},
		{scheduledTime: shift.Session4, recordType: model.AttendanceSession4},
		{scheduledTime: shift.Session5, recordType: model.AttendanceSession5},
	}

	if totalSession <= 0 || totalSession > len(full) {
		totalSession = len(full)
	}
	full = full[:totalSession] // only sessions that actually exist for this class schedule

	switch leave {
	case LeaveMorning:
		// keep whatever falls in the "afternoon" half, bounded by totalSession
		if totalSession <= 3 {
			return nil, errors.New("no afternoon sessions available for this class schedule")
		}
		return full[3:], nil
	case LeaveEvening:
		if totalSession < 3 {
			return full, nil // whole (short) day is "morning"
		}
		return full[:3], nil
	default:
		return full, nil
	}
}

func (s *attendanceservice) getApprovedLeaveSession(ctx context.Context, userID int, check_date string, classscheduleID int, subjectID int) (LeaveSession, error) {
	var leaveRequest model.LeaveRequest
	err := s.db.WithContext(ctx).
		Preload("LeaveDeductType").
		Where("user_id = ?  AND start_date <= ? AND end_date >= ? AND class_schedule_id =? AND subject_id =?",
			userID, check_date, check_date, classscheduleID, subjectID).Order("id ASC").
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

func (s *attendanceservice) CreateAttendance(ctx context.Context, id int, input request.AttendanceRequestCreate) error {

	currentTime := helper.CurrentTime()

	var class model.Class

	if err := s.db.WithContext(ctx).First(&class, input.CompanyID).Error; err != nil {
		return fmt.Errorf("failed to load company: %w", err)
	}

	var user model.User
	if err := s.db.WithContext(ctx).Select("id").First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return err
	}

	var userclass model.UserClass
	if err := s.db.WithContext(ctx).
		Joins("JOIN class ON class.id = user_class.class_id").
		Preload("Class").
		Select("user_class.id, user_class.class_id, user_class.user_id").
		Where(`
        user_class.user_id = ?
        AND user_class.is_active = ?
        AND class.is_active = ?
    `, user.ID, true, true).
		First(&userclass).Error; err != nil {
		return err
	}

	var shift model.Shift
	if err := s.db.WithContext(ctx).Where("id = ?", userclass.Class.ShiftID).First(&shift).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return err
	}

	var classSchedule model.ClassSchedule
	var currentdate = helper.CurrentDate()
	if err := s.db.WithContext(ctx).
		Preload("Subject").
		Where(
			"class_id = ?  AND is_active = ? AND schedule_date = ?  AND start_time <= ? AND end_time > ?",
			userclass.Class.ID,
			true,
			currentdate,
			currentTime,
			currentTime,
		).
		First(&classSchedule).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		return err
	}

	leave, err := s.getApprovedLeaveSession(ctx, user.ID, classSchedule.ScheduleDate, classSchedule.ID, int(classSchedule.SubjectID))
	if err != nil {
		return err
	}

	sessions, err := buildSessionV2(shift, leave, classSchedule.TotalSession)
	if err != nil {
		return err
	}

	var inzone bool

	if !class.CanScanOutsize {
		companyLat, err := strconv.ParseFloat(*class.Latitude, 64)
		if err != nil {
			return fmt.Errorf("invalid company latitude: %w", err)
		}

		companyLng, err := strconv.ParseFloat(*class.Longitude, 64)
		if err != nil {
			return fmt.Errorf("invalid company longitude: %w", err)
		}

		userLat, err := strconv.ParseFloat(input.Latitude, 64)
		if err != nil {
			return fmt.Errorf("invalid user latitude: %w", err)
		}

		userLng, err := strconv.ParseFloat(input.Longitude, 64)
		if err != nil {
			return fmt.Errorf("invalid user longitude: %w", err)
		}

		radius, err := strconv.ParseFloat(class.Radius, 64)
		if err != nil {
			return fmt.Errorf("invalid company radius: %w", err)
		}

		distance := utils.CalculateDistance(
			companyLat, companyLng,
			userLat, userLng,
		)

		inzone = distance <= radius

		if !inzone {
			return errors.New("អ្នកមិនអាចស្កែនក្រៅតំបន់សាលាបានទេ")
		}
	} else {
		inzone = false
	}

	var current sessionConfig
	var record model.AttendanceRecord
	// var attendanceID uint
	// var justCompleted bool
	checkdate := helper.FormatDate(classSchedule.ScheduleDate)

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var attendance model.Attendance
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND check_date = ? AND subject_id = ?", user.ID, classSchedule.ScheduleDate, classSchedule.SubjectID).First(&attendance).Error
		switch {
		case err == nil:

		case errors.Is(err, gorm.ErrRecordNotFound):
			attendance = model.Attendance{
				UserID:          user.ID,
				ClassID:         input.CompanyID,
				ClassScheduleID: classSchedule.ID,
				SubjectID:       int(classSchedule.SubjectID),
				CheckDate:       checkdate,
				Status:          "LEARNING",
				LeaveRequestID:  nil,
				VerifyBy:        nil,
			}
			if err := tx.Create(&attendance).Error; err != nil {
				return fmt.Errorf("failed to create attendance: %w", err)
			}
		default:
			return fmt.Errorf("failed to load attendance: %w", err)
		}
		var existingRecords []model.AttendanceRecord
		if err := tx.Where("attendance_id = ? AND status = ?", attendance.ID, model.StatusPresent).Order("id ASC").Find(&existingRecords).Error; err != nil {
			return fmt.Errorf("failed to load attendance :%w", err)
		}

		recordCount := len(existingRecords)
		maxRecords := len(sessions)

		if recordCount >= maxRecords {
			if err := tx.Model(&model.Attendance{}).Where("id = ?", attendance.ID).
				Update("status", "COMPLETE").Error; err != nil {
				return fmt.Errorf("failed to update attendance status:%w", err)
			}
			return errors.New("all check-in and check-out completed for today")
		}
		current = sessions[recordCount]
		//attendanceType := helper.DetermineAttendanceType(currentTime, current.scheduledTime, current.isCheckIn)
		record = model.AttendanceRecord{
			AttendanceID:    attendance.ID,
			UserID:          user.ID,
			ClassID:         input.CompanyID,
			ShiftID:         shift.ID,
			CheckTime:       &currentTime,
			Type:            current.recordType,
			ClassScheduleID: classSchedule.ID,
			SubjectID:       int(classSchedule.SubjectID),
			Inzone:          inzone,
			Latitude:        input.Latitude,
			Longitude:       input.Longitude,
			Status:          model.StatusPresent,
		}
		if err := tx.Create(&record).Error; err != nil {
			return fmt.Errorf("failed to created attendance record: %w", err)
		}
		// attendanceID = uint(attendance.ID)
		if recordCount+1 >= maxRecords {
			if err := tx.Model(&model.Attendance{}).Where("id = ?", attendance.ID).
				Update("status", "COMPLETE").Error; err != nil {
				return fmt.Errorf("faild to update attendance status %w", err)
			}
			// justCompleted = true
		}

		return nil
	})
	if txErr != nil {
		return txErr
	}

	// _ = attendanceID
	// _ = justCompleted
	return nil
}

func (s *attendanceservice) GetAttendanceDraft(ctx context.Context, id int) (response.AttendanceResponseDraft, error) {

	var user model.User
	if err := s.db.WithContext(ctx).Select("id").First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.AttendanceResponseDraft{}, fmt.Errorf("user not found: %w", err)
		}
		return response.AttendanceResponseDraft{}, fmt.Errorf("failed to load user: %w", err)
	}
	var userclass model.UserClass
	if err := s.db.WithContext(ctx).
		Joins("JOIN class ON class.id = user_class.class_id").
		Preload("Class").
		Select("user_class.id, user_class.class_id, user_class.user_id").
		Where(`
        user_class.user_id = ?
        AND user_class.is_active = ?
        AND class.is_active = ?
		AND user_class.status =?
    `, user.ID, true, true, model.UserClassStatusSTUDY).
		First(&userclass).Error; err != nil {
		return response.AttendanceResponseDraft{}, fmt.Errorf(
			"failed to load user class: %w",
			err,
		)
	}

	var shift model.Shift
	if err := s.db.WithContext(ctx).Where("id = ?", userclass.Class.ShiftID).First(&shift).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.AttendanceResponseDraft{}, fmt.Errorf("shift not found: %w", err)
		}
		return response.AttendanceResponseDraft{}, fmt.Errorf("failed to load shift: %w", err)
	}

	var classSchedule model.ClassSchedule
	var currentdate = helper.CurrentDate()
	var currentTime = helper.CurrentTime()
	if err := s.db.WithContext(ctx).
		Preload("Subject").
		Where(
			"class_id = ?  AND is_active = ? AND schedule_date = ?  AND start_time <= ? AND end_time > ?",
			userclass.Class.ID,
			true,
			currentdate,
			currentTime,
			currentTime,
		).
		First(&classSchedule).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.AttendanceResponseDraft{}, fmt.Errorf("subject schedule not found")
		}

		return response.AttendanceResponseDraft{}, fmt.Errorf("failed to get class schedule: %w", err)
	}

	subjectName := classSchedule.Subject.NameKh

	leave, err := s.getApprovedLeaveSession(ctx, user.ID, classSchedule.ScheduleDate, classSchedule.ID, int(classSchedule.SubjectID))
	if err != nil {
		return response.AttendanceResponseDraft{}, err
	}

	sessions, err := buildSessionV2(shift, leave, classSchedule.TotalSession)
	if err != nil {
		return response.AttendanceResponseDraft{}, err
	}

	var current sessionConfig
	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var attendance model.Attendance
		var existingRecords []model.AttendanceRecord

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND check_date = ? AND subject_id = ?", user.ID, classSchedule.ScheduleDate, classSchedule.SubjectID).First(&attendance).Error

		switch {
		case err == nil:
			if err := tx.Where("attendance_id = ? AND status = ?", attendance.ID, model.StatusPresent).Order("id ASC").Find(&existingRecords).Error; err != nil {
				return fmt.Errorf("failed to load attendance records: %w", err)
			}
		case errors.Is(err, gorm.ErrRecordNotFound):
		default:
			return fmt.Errorf("failed to load attendance: %w", err)
		}

		recordCount := len(existingRecords)
		// if recordCount >= len(sessions) {
		// 	return ErrAllSessionsRecorded
		// }
		current = sessions[recordCount]
		return nil
	})
	if txErr != nil {
		return response.AttendanceResponseDraft{}, txErr
	}

	label, ok := recordTypeLabel[current.recordType]
	if !ok {
		return response.AttendanceResponseDraft{}, fmt.Errorf("unknown record type: %s", current.recordType)
	}
	return response.AttendanceResponseDraft{
		Type:          current.recordType, // now a string, e.g. "session1"
		TypeString:    label,
		ScheduledTime: current.scheduledTime,
		SubjectName:   *subjectName,
		StartTime:     classSchedule.StartTime,
		EndTime:       classSchedule.EndTime,
	}, nil
}

func applyAccessFilterAttendance(query *gorm.DB, db *gorm.DB, role model.Role, user model.User) *gorm.DB {
	switch {
	case role.Level <= 1:
		return query.Where("u.id = ?", user.ID)

		// case role.Level > 1 && role.Level <= 6:
		// 	var classIDs []int
		// 	db.WithContext(query.Statement.Context).
		// 		Model(&model.UserClass{}).
		// 		Where("user_id = ?", user.ID).
		// 		Pluck("class_id", &classIDs)

		// 	if len(classIDs) == 0 {
		// 		return query.Where("1 = 0")
		// 	}
		// 	return query.Where("a.class_id IN ?", classIDs)

	case role.Level >= 2:
		return query

	default:
		return query.Where("1 = 0")
	}
}

func applyCommonFilterAttendance(query *gorm.DB, filter map[string]string) *gorm.DB {
	for key, value := range filter {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		switch key {
		case "name":
			query = query.Where("u.name_kh LIKE ?", "%"+value+"%")
		case "class_id":
			query = query.Where("a.class_id =?", value)
		case "check_date":
			query = query.Where("a.check_date >=?", value)
		case "subject_id":
			query = query.Where("a.subject_id =?", value)
		case "programme_id":
			query = query.Where("c.programme_id =?", value)
		case "generation_id":
			query = query.Where("c.generation_id =?", value)
		case "major_id":
			query = query.Where("c.major_id =?", value)
		case "shift_id":
			query = query.Where("c.shift_id =?", value)
		case "year":
			query = query.Where("c.year =?", value)
		case "semester":
			query = query.Where("c.semester =?", value)
		}
	}
	return query
}

func (s *attendanceservice) GetAttendanceReport(ctx context.Context, id int, filter map[string]string) (*response.AttendanceReportResponse, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Role").First(&user, id).Error; err != nil {
		return nil, err
	}

	type attendanceHeader struct {
		ID          int
		UserID      int
		NameKH      string
		NameEN      string
		Code        string
		Gender      int
		ClassName   string
		MajorName   string
		Generation  string
		GroupName   int
		Term        int
		Year        int
		Semester    int
		ShiftName   string
		SubjectName string
		CheckDate   string
	}
	var headers []attendanceHeader

	q := s.db.WithContext(ctx).Table("attendance a").
		Select(`
			a.id AS id,
			u.id AS user_id,
			u.name_kh AS name_kh,
			u.name_en AS name_en,
			u.code AS code,
			u.gender AS gender,
			c.name AS class_name,
			a.check_date AS check_date,
			m.name_kh AS major_name,
			g.name_kh AS generation,
			c.` + "`group`" + ` AS group_name,
			c.term AS term,
			c.year AS year,
			c.semester AS semester,
			s.name_kh AS subject_name,
			sf.name AS shift_name
		`).
		Joins("LEFT JOIN user u ON u.id = a.user_id").
		Joins("LEFT JOIN class c ON c.id = a.class_id").
		Joins("LEFT JOIN subject s ON s.id = a.subject_id").
		Joins("LEFT JOIN major m ON m.id = c.major_id").
		Joins("LEFT JOIN generation g ON g.id = c.generation_id").
		Joins("LEFT JOIN shift sf ON sf.id = c.shift_id")

	q = applyAccessFilterAttendance(q, s.db, user.Role, user)
	q = applyCommonFilterAttendance(q, filter) // now also handles date_from/date_to
	q = q.Order("u.id ASC, a.check_date ASC")

	if err := q.Scan(&headers).Error; err != nil {
		return nil, err
	}
	if len(headers) == 0 {
		return &response.AttendanceReportResponse{}, nil
	}

	attendanceIDs := make([]int, 0, len(headers))
	headerByAttendanceID := make(map[int]attendanceHeader, len(headers))
	for _, h := range headers {
		attendanceIDs = append(attendanceIDs, h.ID)
		headerByAttendanceID[h.ID] = h
	}

	type recordRow struct {
		AttendanceID int
		Type         string
		CheckTime    string
		Status       string
	}
	var records []recordRow
	if err := s.db.WithContext(ctx).Table("attendance_record ar").
		Select("ar.attendance_id AS attendance_id, ar.type AS type, ar.check_time AS check_time,ar.status AS status").
		Where("ar.attendance_id IN ?", attendanceIDs).
		Scan(&records).Error; err != nil {
		return nil, err
	}

	type colKey struct {
		Date string
		Type string
	}
	sessionOrder := []string{
		model.AttendanceSession1, model.AttendanceSession2, model.AttendanceSession3,
		model.AttendanceSession4, model.AttendanceSession5,
	}

	colSet := map[colKey]bool{}
	dateSet := map[string]bool{}
	recordsByAttendanceID := map[int][]recordRow{}
	for _, r := range records {
		recordsByAttendanceID[r.AttendanceID] = append(recordsByAttendanceID[r.AttendanceID], r)
		h := headerByAttendanceID[r.AttendanceID]
		colSet[colKey{Date: h.CheckDate, Type: r.Type}] = true
		dateSet[h.CheckDate] = true
	}

	dates := make([]string, 0, len(dateSet))
	for d := range dateSet {
		dates = append(dates, d)
	}
	sort.Strings(dates) // works fine if CheckDate is yyyy-mm-dd

	var columns []response.AttendanceReportColumn
	colIndex := map[colKey]int{}
	colNo := 1
	for _, d := range dates {
		for _, t := range sessionOrder {
			if !colSet[colKey{Date: d, Type: t}] {
				continue
			}
			columns = append(columns, response.AttendanceReportColumn{
				ColumnNo:  colNo,
				CheckDate: d,
				Type:      t,
			})
			colIndex[colKey{Date: d, Type: t}] = len(columns) - 1
			colNo++
		}
	}

	type userAgg struct {
		row response.AttendanceReportRow
	}
	userRows := map[int]*userAgg{}
	var userOrder []int

	for _, h := range headers {
		agg, ok := userRows[h.UserID]
		if !ok {
			agg = &userAgg{row: response.AttendanceReportRow{
				UserID:      h.UserID,
				NameKH:      h.NameKH,
				NameEN:      h.NameEN,
				Code:        h.Code,
				Gender:      h.Gender,
				ClassName:   h.ClassName,
				MajorName:   h.MajorName,
				Generation:  h.Generation,
				GroupName:   h.GroupName,
				Term:        h.Term,
				Year:        h.Year,
				Semester:    h.Semester,
				ShiftName:   h.ShiftName,
				SubjectName: h.SubjectName,
				Cells:       make([]response.AttendanceReportCell, len(columns)),
			}}
			userRows[h.UserID] = agg
			userOrder = append(userOrder, h.UserID)
		}

		for _, r := range recordsByAttendanceID[h.ID] {
			idx, ok := colIndex[colKey{Date: h.CheckDate, Type: r.Type}]
			if !ok {
				continue
			}
			status := "A"

			if r.Status == model.StatusPermission {
				status = model.StatusPermission
				agg.row.PermissionCount++
			} else if r.Status == model.StatusAbsence {
				status = model.StatusAbsence
				agg.row.AbsentCount++
			} else if r.Status == model.StatusPresent {
				status = model.StatusPresent
			}
			agg.row.Cells[idx] = response.AttendanceReportCell{Status: status, CheckTime: r.CheckTime}
		}
	}

	rows := make([]response.AttendanceReportRow, 0, len(userOrder))
	for i, uid := range userOrder {
		agg := userRows[uid]
		agg.row.Index = i + 1
		rows = append(rows, agg.row)
	}

	return &response.AttendanceReportResponse{Columns: columns, Rows: rows}, nil
}

func (s *attendanceservice) GetAttendancePDF(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.AttendanceResponseGenerate, *model.PaginationMetadata, error) {
	var attendance []response.AttendanceResponseGenerate
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Role").First(&user, id).Error; err != nil {
		return nil, nil, err
	}
	offset := (pf.Page - 1) * pf.PageSize

	attendancequery := s.db.WithContext(ctx).Table("attendance a").
		Select(`
			a.class_id AS class_id,
			a.id AS id,
			u.id AS user_id,
			u.name_kh AS name_kh,
			u.name_en AS name_en,
			u.code AS code,
			u.gender AS gender,
			c.name AS class_name,
			a.check_date AS check_date,
			a.status AS status,
			s.name_kh AS subject_name,
			CONCAT_WS(' - ', m.name_kh, m.name_en) AS major_name,
			CONCAT_WS(' - ', f.name, f.code) AS faculty_name,
			sf.name AS shift_name,
			g.name_kh AS generation_name,
			c.year AS year,
			c.semester AS semester,
			c.` + "`group`" + ` AS ` + "`group`" + `,
			c.term AS term,
			p.name AS programme_name
		`).
		Joins("LEFT JOIN user u ON u.id = a.user_id").
		Joins("LEFT JOIN class c ON c.id = a.class_id").
		Joins("LEFT JOIN major m ON m.id = c.major_id").
		Joins("LEFT JOIN faculties f ON f.id = m.faculty_id").
		Joins("LEFT JOIN shift sf ON sf.id = c.shift_id").
		Joins("LEFT JOIN generation g ON g.id = c.generation_id").
		Joins("LEFT JOIN programmes p ON p.id = c.programme_id").
		Joins("LEFT JOIN subject s ON s.id = a.subject_id")

	attendancequery = attendancequery.Order("a.id DESC")
	attendancequery = applyAccessFilterAttendance(attendancequery, s.db, user.Role, user)
	attendancequery = applyCommonFilterAttendance(attendancequery, filter)

	var totalCount int64
	countQuery := attendancequery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		return nil, nil, err
	}
	if err := attendancequery.Offset(offset).Limit(pf.PageSize).Scan(&attendance).Error; err != nil {
		return nil, nil, err
	}

	for i := range attendance {
		attendance[i].CheckDate = helper.FormatDate(attendance[i].CheckDate)
	}

	if len(attendance) == 0 {
		return attendance, helper.BuildPaginationMeta(pf, totalCount), nil
	}

	attendanceIDs := make([]int, len(attendance))
	attendanceIndexByID := make(map[int]int, len(attendance))
	for i, a := range attendance {
		attendanceIDs[i] = a.ID
		attendanceIndexByID[a.ID] = i
	}

	var attendancerecords []response.AttendanceRecordResponse

	attendancerecordquery := s.db.WithContext(ctx).Table("attendance_record ar").
		Select(`
			ar.id AS id,
			ar.attendance_id AS attendance_id,
			s.session1 AS session1,
			s.session2 AS session2,
			s.session3 AS session3,
			s.session4 AS session4,
			s.session5 AS session5,
			ar.check_time AS check_time,
			ar.type AS type,
			ar.inzone AS inzone,
			ar.latitude AS latitude,
			ar.longitude AS longitude
		`).
		Joins("LEFT JOIN shift s ON s.id = ar.shift_id").
		Where("ar.attendance_id IN ?", attendanceIDs)

	if err := attendancerecordquery.Scan(&attendancerecords).Error; err != nil {
		return nil, nil, err
	}

	for i := range attendancerecords {
		r := &attendancerecords[i]
		idx, ok := attendanceIndexByID[r.AttendanceID]
		if !ok {
			continue
		}

		switch r.Type {
		case model.AttendanceSession1:
			attendance[idx].Session1 = r.CheckTime
		case model.AttendanceSession2:
			attendance[idx].Session2 = r.CheckTime
		case model.AttendanceSession3:
			attendance[idx].Session3 = r.CheckTime
		case model.AttendanceSession4:
			attendance[idx].Session4 = r.CheckTime
		case model.AttendanceSession5:
			attendance[idx].Session5 = r.CheckTime
		case model.AttendanceSession6:
			attendance[idx].Session6 = r.CheckTime
		}
	}

	return attendance, helper.BuildPaginationMeta(pf, totalCount), nil
}

// func (s *attendanceservice) DeleteAttendance(ctx context.Context, id int) error {
// 	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

// 		if err := tx.
// 			Where("attendance_id = ?", id).
// 			Delete(&model.AttendanceRecord{}).Error; err != nil {

// 			return fmt.Errorf("failed to delete attendance record: %w", err)
// 		}

// 		if err := tx.
// 			Where("id = ?", id).
// 			Delete(&model.Attendance{}).Error; err != nil {

// 			return fmt.Errorf("failed to delete attendance: %w", err)
// 		}

// 		return nil
// 	})
// }

func (s *attendanceservice) UpdateAttendanceRecordStatus(ctx context.Context, recordID int, status string) error {
	result := s.db.WithContext(ctx).
		Table("attendance_record").
		Where("id = ?", recordID).
		Updates(map[string]interface{}{
			"status": status,
		})

	if result.Error != nil {
		return fmt.Errorf("update attendance record: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("attendance record %d not found", recordID)
	}
	return nil
}

func (s *attendanceservice) GetAttendance(ctx context.Context, id int, pf request.Pagination, filter map[string]string) ([]response.AttendanceResponse, *model.PaginationMetadata, error) {
	helper.NormalizePagination(&pf)
	var data []response.AttendanceResponse
	var total int64
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Role").First(&user, id).Error; err != nil {
		return nil, nil, err
	}
	base := func() *gorm.DB {
		return s.db.WithContext(ctx).
			Table("attendance a").
			Joins("LEFT JOIN user u ON u.id = a.user_id").
			Joins("LEFT JOIN class c ON c.id = a.class_id").
			Joins("LEFT JOIN subject s ON s.id = a.subject_id")
	}
	applyFilters := func(tx *gorm.DB) *gorm.DB {
		if v, ok := filter["name"]; ok && v != "" {
			tx = tx.Where("u.name_kh LIKE ?", "%"+v+"%")
		}
		if v, ok := filter["class_id"]; ok && v != "" {
			tx = tx.Where("a.class_id = ?", v)
		}
		if v, ok := filter["subject_id"]; ok && v != "" {
			tx = tx.Where("a.subject_id = ?", v)
		}
		if v, ok := filter["check_date"]; ok && v != "" {
			tx = tx.Where("a.check_date = ?", v)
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
		return tx
	}

	if err := applyFilters(base()).Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("count product: %w", err)
	}

	if total == 0 {
		return []response.AttendanceResponse{}, helper.BuildPaginationMeta(pf, total), nil
	}

	offset := (pf.Page - 1) * pf.PageSize
	dataQuery := applyFilters(base()).Select(`
		a.id AS id,
		a.user_id AS user_id,
		u.name_kh AS name_kh,
		u.name_en AS name_en,
		u.code AS code,
		u.gender AS gender,
		a.class_id AS class_id,
		c.name AS class_name,
		s.name_kh AS subject_name,
		a.check_date AS check_date,
		a.status AS status
	`)
	if err := dataQuery.Offset(offset).Limit(pf.PageSize).Order("id DESC").Scan(&data).Error; err != nil {
		return nil, nil, fmt.Errorf("fetch class: %w", err)
	}
	for i := range data {
		data[i].CheckDate = helper.FormatDate(data[i].CheckDate)
	}
	attendanceIDs := make([]int, len(data))
	for i, a := range data {
		attendanceIDs[i] = a.ID
	}

	var record []response.RecordResponse
	if err := s.db.WithContext(ctx).Table("attendance_record ar").
		Where("ar.attendance_id IN ?", attendanceIDs).Select(`
		ar.id AS id,
		ar.attendance_id AS attendance_id,
		ar.type AS type,
		ar.status AS status
	`).Scan(&record).Error; err != nil {
		return nil, nil, err
	}
	attendanceByID := make(map[int][]response.RecordResponse, len(record))
	for _, r := range record {
		attendanceByID[r.AttendanceID] = append(attendanceByID[r.AttendanceID], r)
	}

	for i := range data {
		data[i].RecordResponse = attendanceByID[data[i].ID]
	}

	return data, helper.BuildPaginationMeta(pf, total), nil

}
