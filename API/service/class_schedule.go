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

	"gorm.io/gorm"
)

type ClassScheduleService interface {
	// GetByClass returns every schedule row for a class (active and
	// inactive), joined with subject for display.
	GetByClass(ctx context.Context, classID int, filter map[string]string) ([]response.ClassScheduleResponse, error)

	// GetAvailableSubjects returns the subjects that are allowed to be
	// scheduled for this class: subjects attached (active) to the class's
	// major for the class's own year/semester.
	GetAvailableSubjects(ctx context.Context, classID int) ([]response.SubjectOption, error)
	GetMajorExam(ctx context.Context, classID int) ([]response.SubjectOption, error)

	Create(ctx context.Context, classID int, input request.ClassScheduleRequestCreate, userID int) error
	Toggle(ctx context.Context, id int) error
}

type classScheduleService struct {
	db *gorm.DB
}

func NewClassScheduleService() ClassScheduleService {
	return &classScheduleService{
		db: config.DB,
	}
}

func (s *classScheduleService) GetByClass(ctx context.Context, classID int, filter map[string]string) ([]response.ClassScheduleResponse, error) {
	var data []response.ClassScheduleResponse

	base := func() *gorm.DB {
		q := s.db.WithContext(ctx).Table("class_schedule cs").
			Joins("JOIN subject sub ON sub.id = cs.subject_id").
			Joins("LEFT JOIN teacher_rates tr ON tr.class_schedule_id = cs.id").
			Joins("LEFT JOIN user t ON t.id = tr.user_id").
			Joins("LEFT JOIN user cr ON cr.id = tr.created_by").
			Where("cs.class_id = ?", classID)

		if v := filter["schedule_date"]; v != "" {
			q = q.Where("cs.schedule_date = ?", v)
		}
		if v := filter["teacher_id"]; v != "" {
			q = q.Where("tr.user_id = ?", v)
		}
		return q
	}

	err := base().
		Select(`
			cs.id AS id,
			cs.class_id AS class_id,
			cs.subject_id AS subject_id,
			sub.code AS subject_code,
			sub.name_kh AS subject_name,
			cs.day_of_week AS day_of_week,
			cs.is_active AS is_active,
			cs.schedule_date AS schedule_date,
			cs.start_time AS start_time,
			cs.end_time AS end_time,
			cs.total_session AS total_session,
			cs.duration_type AS duration_type,
			cs.duration_value AS duration_value,
			cs.total_student AS total_student,
			cs.room AS room,
			cs.is_mission AS is_mission,
			t.name_kh AS name_kh,
			t.name_en AS name_en,
			t.id AS teacher_id,
			tr.hourly_rate AS hourly_rate,
			cr.name_kh AS created_by
		`).
		Order("cs.id DESC").
		Scan(&data).Error
	if err != nil {
		return nil, fmt.Errorf("fetch class schedule: %w", err)
	}

	for i := range data {
		data[i].ScheduleDate = helper.FormatDate(data[i].ScheduleDate)
		data[i].StartTime = helper.FormatTime(data[i].StartTime)
		data[i].EndTime = helper.FormatTime(data[i].EndTime)
	}
	return data, nil
}
func (s *classScheduleService) GetAvailableSubjects(ctx context.Context, classID int) ([]response.SubjectOption, error) {
	var class model.Class
	if err := s.db.WithContext(ctx).Where("id = ?", classID).First(&class).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.New(apperror.CodeNotFound, "class not found", nil)
		}
		return nil, apperror.New(apperror.CodeInternal, "failed to fetch class", nil)
	}

	var data []response.SubjectOption
	err := s.db.WithContext(ctx).
		Table("major_subject ms").
		Joins("JOIN subject sub ON sub.id = ms.subject_id").
		Where("ms.major_id = ? AND ms.year = ? AND ms.semester = ? AND ms.is_active = ? AND ms.generation_id = ? AND ms.programme_id = ?",
			class.MajorID, class.Year, class.Semester, true, class.GenerationID, class.ProgrammeID).
		Select(`
			sub.id AS id,
			sub.code AS code,
			sub.name_kh AS name_kh,
			sub.name_en AS name_en
		`).
		Order("sub.id ASC").
		Scan(&data).Error
	if err != nil {
		return nil, fmt.Errorf("fetch available subjects: %w", err)
	}

	return data, nil
}

func (s *classScheduleService) GetMajorExam(ctx context.Context, classID int) ([]response.SubjectOption, error) {
	var class model.Class
	if err := s.db.WithContext(ctx).Where("id = ?", classID).First(&class).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.New(apperror.CodeNotFound, "class not found", nil)
		}
		return nil, apperror.New(apperror.CodeInternal, "failed to fetch class", nil)
	}

	var data []response.SubjectOption
	err := s.db.WithContext(ctx).
		Table("major_exam ms").
		Joins("JOIN subject sub ON sub.id = ms.subject_id").
		Where("ms.major_id = ? AND ms.is_active = ? AND ms.generation_id = ? AND ms.programme_id = ?",
			class.MajorID, true, class.GenerationID, class.ProgrammeID).
		Select(`
			sub.id AS id,
			sub.code AS code,
			sub.name_kh AS name_kh,
			sub.name_en AS name_en
		`).
		Order("sub.id ASC").
		Scan(&data).Error
	if err != nil {
		return nil, fmt.Errorf("fetch available subjects: %w", err)
	}

	return data, nil
}

func (s *classScheduleService) Create(ctx context.Context, classID int, input request.ClassScheduleRequestCreate, userID int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var class model.Class
		if err := tx.Where("id = ?", classID).First(&class).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "class not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch class", nil)
		}

		// The subject must actually belong to this class's major for this
		// class's year/semester (mirrors GetAvailableSubjects, enforced
		// again server-side so the frontend list can't be bypassed).
		var count int64
		if err := tx.Model(&model.MajorSubject{}).
			Where("major_id = ? AND subject_id = ? AND year = ? AND semester = ? AND is_active = ?",
				class.MajorID, input.SubjectID, class.Year, class.Semester, true).
			Count(&count).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to validate subject", nil)
		}
		if count == 0 {
			return apperror.New(apperror.CodeInvalidInput, "subject is not part of this class's curriculum for its year/semester", nil)
		}

		newdata := model.ClassSchedule{
			ClassID:       int64(classID),
			SubjectID:     input.SubjectID,
			DayOfWeek:     input.DayOfWeek,
			ScheduleDate:  input.ScheduleDate,
			StartTime:     input.StartTime,
			EndTime:       input.EndTime,
			TotalSession:  input.TotalSession,
			DurationType:  input.DurationType,
			DurationValue: input.DurationValue,
			IsActive:      true,
			ClassDetailID: input.ClassDetailID,
			TotalStudent:  input.TotalStudent,
			Room:          input.Room,
			IsMission:     input.IsMission,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to create class schedule", nil)
		}
		newteacherRate := model.TeacherRate{
			UserID:          int64(input.TeacherID),
			ClassID:         int64(classID),
			HourlyRate:      input.HourlyRate,
			EffectiveDate:   input.EffectiveDate,
			EndDate:         input.EndDate,
			Active:          true,
			CreatedBy:       userID,
			ClassScheduleID: newdata.ID,
		}
		if err := tx.Create(&newteacherRate).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to create teacher rate", nil)
		}
		return nil
	})
}

func (s *classScheduleService) Toggle(ctx context.Context, id int) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := utils.ToggleStatus[model.ClassSchedule](ctx, tx, id); err != nil {
			return err
		}

		if err := tx.Model(&model.TeacherRate{}).
			Where("class_schedule_id = ?", id).
			Update("active", gorm.Expr("NOT active")).Error; err != nil {
			return err
		}

		return nil
	})
}
