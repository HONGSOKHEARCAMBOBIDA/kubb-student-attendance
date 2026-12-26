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

type CompanyService interface {
	//GetCompanyColor(userID int) (response.CompanyColor, error)
	GetClassNoPagination(ctx context.Context) ([]response.ClassNoPaginationResponse, error)
	GetClass(id int, ctx context.Context, pf request.Pagination, filter map[string]string) ([]response.ClassResponse, *model.PaginationMetadata, error)
	GetClassScan(ctx context.Context, id int) ([]response.ClassScanResponse, error)
	CreateClass(ctx context.Context, input request.ClassRequestCreate) error
	UpdateClass(ctx context.Context, id int, input request.ClassRequestUpdate) error
	ChangeStatusClass(ctx context.Context, id int) error
	UpdateTelegram(ctx context.Context, id int, input request.CompanyRequestUpdateTelegram) error
	ShowManageCompany(ctx context.Context, id int) ([]helper.ManageCompany, error)
	GetMajor(ctx context.Context) ([]model.Major, error)
	GetShift(ctx context.Context) ([]model.Shift, error)
	CreateShift(ctx context.Context, input request.ShiftRequestCreate) error
	UpdateShift(ctx context.Context, id int, input request.ShiftRequestUpdate) error
	GetGeneration(ctx context.Context) ([]model.Generation, error)
	CreateGeneration(ctx context.Context, input request.GenerationRequestCreate) error
	UpdateGeneration(ctx context.Context, id int, input request.GenerationRequestUpdate) error
	ToggleGeneration(ctx context.Context, id int) error
	GetProgramme(ctx context.Context) ([]model.Programme, error)
	GetFaculty(ctx context.Context) ([]model.Faculty, error)
	SaveFaculty(ctx context.Context, input *model.Faculty) error
	UpdateExamFinal(ctx context.Context, id int) error
	CreateExamPlatform(ctx context.Context, input request.ExamPlatform, userID int) error
	ListExamPlatforms(ctx context.Context, classID int) ([]response.ExamPlatform, error)
	UpdateExamPlatform(ctx context.Context, id int, input request.ExamPlatformRequestUpdate, userID int) error
	DeleteExamPlatform(ctx context.Context, id int) error
	UpdateExamPlatformDetail(ctx context.Context, id int, input request.ExamPlatformDetail) error
	CreateClassDetail(ctx context.Context, input []request.ClassDetail) error
	GetClassDetail(ctx context.Context, classID int) ([]response.ClassDetail, error)
	UpdateClassDetail(ctx context.Context, id int, input request.ClassDetail) error
	InsertUserClass(ctx context.Context, id int, studentIDs []int) error
	GetAdmission(ctx context.Context, filter map[string]string) ([]response.Admission, error)
	RemoveUserClass(ctx context.Context, id int) error
}

type companyservice struct {
	db *gorm.DB
}

func NewCompanyService() CompanyService {
	return &companyservice{
		db: config.DB,
	}
}

func (s *companyservice) CreateShift(ctx context.Context, input request.ShiftRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := model.Shift{
			Name:     input.Name,
			Session1: input.Session1,
			Session2: input.Session2,
			Session3: input.Session3,
			Session4: input.Session4,
			Session5: input.Session5,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *companyservice) CreateGeneration(ctx context.Context, input request.GenerationRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := model.Generation{
			NameKh:    input.NameKh,
			NameEn:    input.NameEn,
			Code:      input.Code,
			StartYear: input.StartYear,
			EndYear:   input.EndYear,
			IsActive:  true,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *companyservice) UpdateShift(ctx context.Context, id int, input request.ShiftRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.Shift
		if err := tx.Where("id = ?", id).First(&data).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "classcurriculumn not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch classcurriculumn", nil)
		}
		data.Name = input.Name
		data.Session1 = input.Session1
		data.Session2 = input.Session2
		data.Session3 = input.Session3
		data.Session4 = input.Session4
		data.Session5 = input.Session5
		if err := tx.Save(&data).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to update product", nil)
		}
		return nil
	})
	return err
}

func (s *companyservice) UpdateGeneration(ctx context.Context, id int, input request.GenerationRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.Generation
		if err := tx.Where("id = ?", id).First(&data).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "classcurriculumn not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch classcurriculumn", nil)
		}
		data.NameKh = input.NameKh
		data.NameEn = input.NameEn
		data.Code = input.Code
		data.StartYear = input.StartYear
		data.EndYear = input.EndYear
		if err := tx.Save(&data).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to update product", nil)
		}
		return nil
	})
	return err
}

func (s *companyservice) ToggleGeneration(ctx context.Context, id int) error {
	return utils.ToggleStatus[model.Generation](ctx, s.db, id)
}

func (s *companyservice) GetClassNoPagination(ctx context.Context) ([]response.ClassNoPaginationResponse, error) {
	var data []response.ClassNoPaginationResponse
	if err := s.db.WithContext(ctx).Table("class c").Where("c.is_active = ?", true).Order("c.id DESC").Find(&data).Error; err != nil {
		return nil, err
	}
	return data, nil
}

func (s *companyservice) GetMajor(ctx context.Context) ([]model.Major, error) {
	var data []model.Major

	if err := s.db.WithContext(ctx).
		Where("is_active = ?", 1).
		Order("id ASC").
		Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

func (s *companyservice) GetShift(ctx context.Context) ([]model.Shift, error) {
	var data []model.Shift

	if err := s.db.WithContext(ctx).
		Order("id ASC").
		Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

func (s *companyservice) GetGeneration(ctx context.Context) ([]model.Generation, error) {
	var data []model.Generation

	if err := s.db.WithContext(ctx).
		Order("id ASC").
		Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

func (s *companyservice) GetProgramme(ctx context.Context) ([]model.Programme, error) {
	var data []model.Programme

	if err := s.db.WithContext(ctx).
		Order("id ASC").
		Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

func (s *companyservice) GetFaculty(ctx context.Context) ([]model.Faculty, error) {
	var data []model.Faculty

	if err := s.db.WithContext(ctx).
		Order("id ASC").
		Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

// func (s *companyservice) GetCompanyColor(userID int) (response.CompanyColor, error) {
// 	var color response.CompanyColor

// 	err := s.db.Table("company AS c").
// 		Select(`c.color AS color`).
// 		Joins("LEFT JOIN user u ON u.company_id = c.id").
// 		Where("u.id = ?", userID).
// 		Scan(&color).Error

// 	if err != nil {
// 		return color, err
// 	}

// 	return color, nil
// }

func (s *companyservice) GetClass(id int, ctx context.Context, pf request.Pagination, filter map[string]string) ([]response.ClassResponse, *model.PaginationMetadata, error) {
	helper.NormalizePagination(&pf)
	var data []response.ClassResponse
	var total int64
	var user model.User
	if err := s.db.WithContext(ctx).Preload("Role").First(&user, id).Error; err != nil {
		return nil, nil, err
	}
	base := func() *gorm.DB {
		return s.db.WithContext(ctx).
			Table("class c").
			Joins("LEFT JOIN major AS m ON m.id = c.major_id").
			Joins("LEFT JOIN faculties f ON f.id = m.faculty_id").
			Joins("LEFT JOIN shift AS sh ON sh.id = c.shift_id").
			Joins("LEFT JOIN generation AS g ON g.id = c.generation_id").
			Joins("LEFT JOIN programmes AS p ON p.id = c.programme_id").
			Joins("LEFT JOIN user AS u ON u.id = c.controlled_by")
	}
	applyFilters := func(tx *gorm.DB) *gorm.DB {
		if v, ok := filter["name"]; ok && v != "" {
			tx = tx.Where("c.name LIKE ?", "%"+v+"%")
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
		if v, ok := filter["controlled_by"]; ok && v != "" {
			tx = tx.Where("c.controlled_by = ?", v)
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
		return []response.ClassResponse{}, helper.BuildPaginationMeta(pf, total), nil
	}

	offset := (pf.Page - 1) * pf.PageSize
	dataQuery := applyFilters(base()).Select(`
		c.id AS id,
		c.name AS name,
		c.type AS type,
		c.is_active AS is_active,
		c.latitude AS latitude,
		c.longitude AS longitude,
		c.radius AS radius,
		c.bot_token AS bot_token,
		c.group_chatID AS group_chatID,
		c.can_scan_outsize AS can_scan_outsize,
		c.major_id AS major_id,
		m.name_kh AS major_name,
		f.name AS faculty_name,
		c.shift_id AS shift_id,
		sh.name AS shift_name,
		c.generation_id AS generation_id,
		g.name_kh AS generation_name,
		g.start_year AS generation_start,
		g.end_year AS generation_end,
		c.year AS year,
		c.semester AS semester,
		c.` + "`group`" + ` AS ` + "`group`" + `,
		c.term AS term,
		c.programme_id AS programme_id,
		c.exam_final AS exam_final,
		p.name AS programme_name,
		u.id AS controlled_by,
		u.name_kh AS controlled_by_name
	`)

	dataQuery = helper.ManageClassFilter(dataQuery, s.db, user)
	if err := dataQuery.Offset(offset).Limit(pf.PageSize).Order("id DESC").Scan(&data).Error; err != nil {
		return nil, nil, fmt.Errorf("fetch class: %w", err)
	}

	classIDs := make([]int, len(data))
	for i, c := range data {
		classIDs[i] = c.ID
	}

	var students []response.StudentWithClass
	if err := s.db.WithContext(ctx).Table("user u").
		Joins("INNER JOIN user_class uc ON uc.user_id = u.id").
		Joins("LEFT JOIN student_profile sp ON sp.user_id = u.id").
		Joins("LEFT JOIN student_category sc ON sc.id = sp.student_category_id").
		Where("uc.class_id IN ?", classIDs).
		Select(`
		u.id AS id,
		u.name_kh AS name_kh,
		u.name_en AS name_en,
		u.gender AS gender,
		u.code AS code,
		uc.class_id AS class_id,
		uc.status AS status,
		uc.id AS user_class_id,
		uc.exam_in AS exam_in,
		uc.exam_out AS exam_out,
		uc.exam_in_date AS exam_in_date,
		uc.exam_out_date,
		uc.status_changed_at,
		uc.note AS note,
		sc.name AS student_category
	`).Scan(&students).Error; err != nil {
		return nil, nil, err
	}

	for i := range students {
		students[i].ExamInDate = helper.FormatDate(students[i].ExamInDate)
		students[i].ExamOutDate = helper.FormatDate(students[i].ExamOutDate)
		students[i].StatusChangedAt = helper.FormatDate(students[i].StatusChangedAt)
	}

	studentByClass := make(map[int][]response.UserResponse, len(data))
	for _, st := range students {
		studentByClass[st.ClassID] = append(studentByClass[st.ClassID], st.UserResponse)
	}

	for i := range data {
		data[i].UserResponse = studentByClass[data[i].ID]
	}

	return data, helper.BuildPaginationMeta(pf, total), nil
}

func (s *companyservice) GetClassScan(ctx context.Context, id int) ([]response.ClassScanResponse, error) {
	var user model.User
	if err := s.db.WithContext(ctx).
		Select("id", "role_id").
		Preload("Role").
		First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to load user: %w", err)
	}

	var class []response.ClassScanResponse
	query := s.db.WithContext(ctx).Table("class AS c").
		Select(`
			c.id AS id,
			c.name AS name,
			c.year AS year,
			c.semester AS semester,
			p.name AS programme_name
		`).Joins("LEFT JOIN programmes p ON p.id = c.programme_id")
	query = helper.ManageClassFilter(query, s.db, user)

	if err := query.Scan(&class).Error; err != nil {
		return nil, fmt.Errorf("failed to scan company data: %w", err)
	}
	return class, nil
}

func (s *companyservice) CreateClass(ctx context.Context, input request.ClassRequestCreate) error {
	tx := s.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	var lat, lng *string

	if input.MapLink != nil && *input.MapLink != "" {
		latitude, longitude, err := utils.ExtractLatLngFromGoogleMapsURL(*input.MapLink)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("invalid map_link: %w", err)
		}

		lat = &latitude
		lng = &longitude
	}

	newClass := model.Class{
		Name:           &input.Name,
		Type:           input.Type,
		IsActive:       true,
		Latitude:       lat,
		Longitude:      lng,
		Radius:         input.Radius,
		BotToken:       nil,
		GroupChatID:    nil,
		CanScanOutsize: input.CanScanOutsize,
		MajorID:        input.MajorID,
		ShiftID:        input.ShiftID,
		GenerationID:   input.GenerationID,
		Year:           input.Year,
		Semester:       input.Semester,
		Group:          input.Group,
		Term:           input.Term,
		ProgrammeID:    input.ProgrammeID,
		ControlledBy:   input.ControlledBy,
		ExamFinal:      false,
	}

	if err := tx.Create(&newClass).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *companyservice) UpdateClass(ctx context.Context, id int, input request.ClassRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.Class
		if err := tx.Where("id = ?", id).First(&data).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "classcurriculumn not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch classcurriculumn", nil)
		}
		data.Name = &input.Name
		data.Type = input.Type
		data.MajorID = input.MajorID
		data.ShiftID = input.ShiftID
		data.GenerationID = input.GenerationID
		data.Year = input.Year
		data.Semester = input.Semester
		data.Group = input.Group
		data.Term = input.Term
		data.ProgrammeID = input.ProgrammeID
		data.ControlledBy = input.ControlledBy
		data.CanScanOutsize = input.CanScanOutsize
		if err := tx.Save(&data).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to update product", nil)
		}
		return nil
	})
	return err
}

func (s *companyservice) ChangeStatusClass(ctx context.Context, id int) error {
	result := s.db.WithContext(ctx).Model(&model.Class{}).Where("id =?", id).Update("is_active", gorm.Expr("NOT is_active"))
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (s *companyservice) UpdateTelegram(ctx context.Context, id int, input request.CompanyRequestUpdateTelegram) error {
	updates := map[string]interface{}{}
	if input.BotToken != nil {
		encryptedBottoken, err := utils.EncryptBotToken(*input.BotToken)
		if err != nil {
			return err
		}
		updates["bot_token"] = encryptedBottoken
	}
	if input.GroupLink != nil {
		chatID, err := utils.ResolveTelegramChatID(*input.BotToken, *input.GroupLink)
		if err != nil {
			return fmt.Errorf("could not resolve group link")
		}
		chatIDStr := fmt.Sprintf("%d", chatID)
		encryptedChatID, err := utils.EncryptChatID(chatIDStr)
		if err != nil {
			return err
		}
		updates["group_chatID"] = encryptedChatID
	}
	if len(updates) == 0 {
		return errors.New(" no field to update")
	}
	result := s.db.WithContext(ctx).Model(&model.Company{}).Where("id =?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (s *companyservice) ShowManageCompany(ctx context.Context, id int) ([]helper.ManageCompany, error) {
	var user model.User

	if err := s.db.WithContext(ctx).
		Preload("Role").
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}

	managecompany := helper.ShowManageCompany(user)

	return managecompany, nil
}

func (s *companyservice) UpdateExamFinal(ctx context.Context, id int) error {
	result := s.db.WithContext(ctx).Model(&model.Class{}).Where("id =?", id).Update("exam_final", gorm.Expr("NOT exam_final"))
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (s *companyservice) CreateExamPlatform(ctx context.Context, input request.ExamPlatform, userID int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newexamplatform := model.ExamPlatform{
			ClassID:    input.ClassID,
			Type:       input.Type,
			StartUse:   input.StartUse,
			ExpireDate: input.ExpireDate,
			ShowResult: input.ShowResult,
			CreateBy:   userID,
			CheckBy:    input.CheckBy,
		}
		if err := tx.Create(&newexamplatform).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "Faild to create", err)
		}
		details := make([]model.ExamPlatformDetail, 0, len(input.ExamPlatformDetail))
		for _, d := range input.ExamPlatformDetail {
			detail := model.ExamPlatformDetail{
				ExamPlatformID: int64(newexamplatform.ID),
				SubjectID:      d.SubjectID,
				ExamDate:       d.ExamDate,
				StartTime:      d.StartTime,
				EndTime:        d.EndTime,
				TeacherID:      d.TeacherID,
				DocumentURL:    d.DocumentURL,
			}
			details = append(details, detail)
		}
		if err := tx.Create(&details).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "Faild to create detail", err)
		}
		return nil
	})
	return err
}

type ExamPlatformWithDetails struct {
	model.ExamPlatform
	Details []model.ExamPlatformDetail `json:"details"`
}

func (s *companyservice) ListExamPlatforms(ctx context.Context, classID int) ([]response.ExamPlatform, error) {
	var data []response.ExamPlatform

	if err := s.db.WithContext(ctx).
		Table("exam_platform ep").
		Joins("LEFT JOIN user cr ON cr.id = ep.create_by").
		Joins("LEFT JOIN user cb ON cb.id = ep.check_by").
		Where("ep.class_id = ?", classID).
		Select(`
			ep.id AS id,
			ep.class_id AS class_id,
			ep.type AS type,
			ep.start_use AS start_use,
			ep.expire_date AS expire_date,
			ep.show_result AS show_result,
			cr.id AS create_by,
			cr.name_kh AS create_by_name,
			cb.id AS check_by,
			cb.name_kh AS check_by_name
		`).
		Scan(&data).Error; err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return data, nil
	}

	platformIDs := make([]int, len(data))
	for i, p := range data {
		platformIDs[i] = p.ID
	}

	var details []response.ExamPlatformDetail
	if err := s.db.WithContext(ctx).
		Table("exam_platform_detail epd").
		Joins("LEFT JOIN subject s ON s.id = epd.subject_id").
		Joins("LEFT JOIN user t ON t.id = epd.teacher_id").
		Where("epd.exam_platform_id IN ?", platformIDs).
		Select(`
			epd.id AS id,
			epd.exam_platform_id AS exam_platform_id,
			s.id AS subject_id,
			s.code AS subject_code,
			s.name_kh AS subject_name,
			epd.exam_date AS exam_date,
			epd.start_time AS start_time,
			epd.end_time AS end_time,
			t.id AS teacher_id,
			t.name_kh AS teacher_name
		`).
		Scan(&details).Error; err != nil {
		return nil, err
	}

	detailsByPlatform := make(map[int][]response.ExamPlatformDetail, len(data))
	for _, d := range details {
		d.ExamDate = helper.FormatDate(d.ExamDate)
		d.StartTime = helper.FormatTime(d.StartTime)
		d.EndTime = helper.FormatTime(d.EndTime)

		id := int(d.ExamPlatformID)
		detailsByPlatform[id] = append(detailsByPlatform[id], d)
	}

	for i := range data {
		data[i].ExamPlatformDetail = detailsByPlatform[data[i].ID]
	}

	return data, nil
}

func (s *companyservice) UpdateExamPlatform(ctx context.Context, id int, input request.ExamPlatformRequestUpdate, userID int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.ExamPlatform
		if err := tx.Where("id =?", id).First(&data).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "exam template not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch exam template", nil)
		}
		data.StartUse = input.StartUse
		data.ExpireDate = input.ExpireDate
		data.ShowResult = input.ShowResult
		data.CheckBy = input.CheckBy
		data.CreateBy = userID
		if err := tx.Save(&data).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to update exam plateform", nil)
		}
		return nil
	})
	return err
}

func (s *companyservice) DeleteExamPlatform(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("exam_platform_id = ?", id).
			Delete(&model.ExamPlatformDetail{}).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to delete exam details", nil)
		}

		updates := map[string]any{}
		var data model.ExamPlatform
		if err := tx.First(&data, id).Error; err != nil {
			return err
		}

		switch data.Type {
		case string(model.ExamPlatformTypeENTRANCE):
			updates["exam_in"] = true
			updates["exam_in_date"] = nil
			updates["exam_platform_id"] = nil
		case string(model.ExamPlatformTypeEXIT): // ប្រឡងចេញ
			updates["exam_out"] = true
			updates["exam_out_date"] = nil
			updates["exam_platform_id"] = nil
		}

		if len(updates) == 0 {
			return nil
		}

		if err := tx.Model(&model.UserClass{}).Where("exam_platform_id =?", id).Updates(updates).Error; err != nil {
			return err
		}

		res := tx.Where("id = ?", id).Delete(&model.ExamPlatform{})
		if res.Error != nil {
			return apperror.New(apperror.CodeInternal, "failed to delete exam platform", nil)
		}
		if res.RowsAffected == 0 {
			return apperror.New(apperror.CodeNotFound, "exam platform not found", nil)
		}

		return nil
	})
}

func (s *companyservice) UpdateExamPlatformDetail(ctx context.Context, id int, input request.ExamPlatformDetail) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.ExamPlatformDetail
		if err := tx.Where("id = ?", id).First(&data).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.New(apperror.CodeNotFound, "exam template not found", nil)
			}
			return apperror.New(apperror.CodeInternal, "failed to fetch exam template", nil)
		}
		data.SubjectID = input.SubjectID
		data.ExamDate = input.ExamDate
		data.StartTime = input.StartTime
		data.EndTime = input.EndTime
		data.TeacherID = input.TeacherID
		if err := tx.Save(&data).Error; err != nil {
			return apperror.New(apperror.CodeInternal, "failed to update exam plateform", nil)
		}
		return nil
	})
	return err
}

func (s *companyservice) CreateClassDetail(ctx context.Context, input []request.ClassDetail) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		datas := make([]model.ClassDetail, 0, len(input))
		for _, d := range input {
			data := model.ClassDetail{
				ClassID:      d.ClassID,
				SubjectID:    d.SubjectID,
				Credit:       d.Credit,
				TotalSession: d.TotalSession,
				TeacherID:    d.TeacherID,
				MeetingType:  d.MeetingType,
				MeetingLink:  d.MeetingLink,
			}
			datas = append(datas, data)
		}
		if err := tx.Create(&datas).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *companyservice) GetClassDetail(ctx context.Context, classID int) ([]response.ClassDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	scheduleSub := s.db.WithContext(ctx).
		Table("class_schedule").
		Select(`
        class_detail_id,
        COALESCE(
            SUM(
                CASE
                    WHEN duration_type = 'SESSION'
                    THEN duration_value * 1.5
                    WHEN duration_type = 'HOUR'
                    THEN duration_value
                    ELSE 0
                END
            ), 0
        ) AS total_hours
    `).
		Where("is_active = ?", 1).
		Group("class_detail_id")

	data := make([]response.ClassDetail, 0)
	if err := s.db.WithContext(ctx).
		Table("class_detail AS cd").
		Select(`
			cd.id AS id,
			cd.class_id AS class_id,
			s.id AS subject_id,
			s.name_kh AS subject_name,
			cd.credit AS credit,
			cd.total_session AS total_sessions,
			u.id AS teacher_id,
			u.name_kh AS teacher_name,
			cd.midterm AS midterm,
			cd.final AS final,
			cd.meeting_type AS meeting_type,
			cd.meeting_link AS meeting_link,
			(cd.credit * cd.total_session *1.5) - (COALESCE(cs.total_hours, 0) ) AS remaining_hours
		`).
		Joins("LEFT JOIN subject s ON s.id = cd.subject_id").
		Joins("LEFT JOIN user u ON u.id = cd.teacher_id").
		Joins("LEFT JOIN (?) AS cs ON cs.class_detail_id = cd.id", scheduleSub).
		Where("cd.class_id = ?", classID).
		Scan(&data).Error; err != nil {
		return nil, err
	}
	return data, nil
}

func (s *companyservice) UpdateClassDetail(ctx context.Context, id int, input request.ClassDetail) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var data model.ClassDetail
		if err := tx.Where("id =?", id).First(&data).Error; err != nil {
			return err
		}
		data.SubjectID = input.SubjectID
		data.Credit = input.Credit
		data.TotalSession = input.TotalSession
		data.TeacherID = input.TeacherID
		data.Midterm = input.Midterm
		data.Final = input.Final
		data.MeetingType = input.MeetingType
		data.MeetingLink = input.MeetingLink
		if err := tx.Save(&data).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *companyservice) SaveFaculty(ctx context.Context, input *model.Faculty) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	return s.db.WithContext(ctx).Save(input).Error
}

func (s *companyservice) InsertUserClass(ctx context.Context, classID int, studentIDs []int) error {
	if len(studentIDs) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	records := make([]model.UserClass, 0, len(studentIDs))
	for _, studentID := range studentIDs {
		records = append(records, model.UserClass{
			UserID:   int64(studentID),
			ClassID:  int64(classID),
			IsActive: true,
			Status:   model.UserClassStatusSTUDY,
		})
	}

	if err := s.db.WithContext(ctx).CreateInBatches(&records, 100).Error; err != nil {
		return fmt.Errorf("insert user classes (class_id=%d): %w", classID, err)
	}

	return nil
}

func (s *companyservice) GetAdmission(ctx context.Context, filter map[string]string) ([]response.Admission, error) {
	var data []response.Admission

	tx := s.db.WithContext(ctx).
		Table("admissions AS a").
		Joins("LEFT JOIN user u ON u.id = a.student_id").
		Joins("LEFT JOIN generation g ON g.id = a.generation_id").
		Joins("LEFT JOIN programmes p ON p.id = a.programme_id").
		Joins("LEFT JOIN faculties f ON f.id = a.faculty_id").
		Joins("LEFT JOIN major m ON m.id = a.major_id").
		Joins("LEFT JOIN shift sh ON sh.id = a.shift_id")

	if v := filter["name"]; v != "" {
		like := "%" + v + "%"
		tx = tx.Where("(u.name_kh LIKE ? OR u.name_en LIKE ?)", like, like)
	}
	if v := filter["generation_id"]; v != "" {
		tx = tx.Where("a.generation_id = ?", v)
	}
	if v := filter["programme_id"]; v != "" {
		tx = tx.Where("a.programme_id = ?", v)
	}
	if v := filter["major_id"]; v != "" {
		tx = tx.Where("a.major_id = ?", v)
	}
	if v := filter["shift_id"]; v != "" {
		tx = tx.Where("a.shift_id = ?", v)
	}
	if v := filter["year"]; v != "" {
		tx = tx.Where("a.year = ?", v)
	}

	err := tx.Select(`
			a.id AS id,
			a.student_id AS student_id,
			u.name_kh AS name_kh,
			u.name_en AS name_en,
			u.gender AS gender,
			u.code AS code,
			g.name_kh AS generation_name,
			p.name AS programme_name,
			f.name AS faculty_name,
			m.name_kh AS major_name,
			sh.name AS shift_name,
			a.year AS year
		`).
		Scan(&data).Error
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (s *companyservice) RemoveUserClass(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id =?", id).Delete(&model.UserClass{}).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}
