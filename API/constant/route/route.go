package route

const (

	// Authentication
	Login     = "login"
	LoginByQr = "loginbyqr"
	Refresh   = "refresh"
	Logout    = "logout"

	// Company
	AddCompany               = "add.company"
	ViewClassNoPagination    = "view.class.no.pagination"
	ViewCompany              = "view.company"
	ViewMajor                = "view.Major"
	ViewShift                = "view.Shift"
	ViewGeneration           = "view.Generation"
	AddGeneration            = "add.Generation"
	UpdateGeneration         = "update.Generation/:id"
	ToggleGeneration         = "toggle.Generation/:id"
	ViewProgramme            = "view.Programme"
	ViewFaculty              = "view.Faculty"
	SavePOSTFaculty          = "save.faculty"
	SavePUTFaculty           = "save.faculty/:id"
	EditCompany              = "edit.company/:id"
	EditTelegram             = "edit.telegram/:id"
	ViewManageCompany        = "view.manage.company"
	ViewCompanyColor         = "view.company.color"
	ViewCompanyScan          = "view.company.scan"
	ToggleClassStatus        = "toggle.status.class/:id"
	UpdateExamFinal          = "update.exam.final/:id"
	CreateExamPlatform       = "create.exam.platform"
	UpdateExamPlatform       = "update.exam.platform/:id"
	UpdateExamPlatformDetail = "update.exam.platform.detail/:id"
	DeleteExamPlatform       = "delete.exam.platform/:id"
	GetExamPlatform          = "get.exam.platform/:id"
	UploadExamDocument       = "upload.exam.document"
	InsertUserClass          = "insert.user.class/:id"
	ViewAdmission            = "view.admission"
	RemoveUserClass          = "remove.userclass/:id"
	// User
	AddUser           = "add.user"
	AddUserMain       = "add.user.main"
	AddUserClass      = "add.user.class"
	AddUserExcell     = "add.user.excell"
	ViewUser          = "view.user"
	EditUser          = "edit.user/:id"
	ToggleUserStatus  = "toggle.status.user/:id"
	ChangePassword    = "change.password"
	CountUser         = "count.user"
	DeleteUser        = "delete.user/:id"
	ViewUserData      = "view.user.data"
	ViewUserApprove   = "view.user.approve"
	VerifyUser        = "verify.user/:id"
	AddStudentExam    = "add.student.exam"
	ViewStudentExam   = "view.student.exam/:id"
	DeleteStudentExam = "delete.student.exam/:id"
	// Shift
	EditShift = "edit.shift/:id"
	AddShift  = "add.shift"

	// Attendance
	AddAttendance         = "add.attendance"
	ViewAttendance        = "view.attendance"
	ViewAttendanceReport  = "view.attendance.report"
	ViewAttendanceDraft   = "view.attendance.draft"
	EditAttendance        = "edit.attendance"
	DeleteAttendance      = "delete.attendance/:id"
	ViewAttendanceForEdit = "view.attendance.for.edit"
	UpdateAttendance      = "update.attendance/:id"

	// Payroll
	AddPayroll            = "add.payroll"
	ViewPayroll           = "view.payroll"
	ViewPayrollDraft      = "view.payroll.draft"
	EditPayroll           = "edit.payroll"
	DeletePayroll         = "delete.payroll"
	GenerateAttendancePDF = "generate.attendance.pdf"

	// Role
	ViewRole = "view.role"
	EditRole = "edit.role/:id"
	AddRole  = "add.role"

	// BackUp
	CreateBackup   = "add.backup"
	ViewBackup     = "view.backup"
	DownloadBackup = "view.download.backup"
	DeleteBackup   = "delete.backup"

	// LeaveDeduction
	ViewLeaveDeductType = "view.leave.deduct.type"

	// LeaveType
	ViewLeave     = "view.leave.type"
	AddLeaveType  = "add.leave.type"
	EditLeaveType = "edit.leave.type/:id"
	CountLeave    = "count.leave"
	RollbackLeave = "roll.back.leave/:id"

	// LeaveRequest
	ViewLeaveRequest                    = "view.leave.request"
	ViewNotPermisionLeave               = "view.not.permission.leave/:id"
	ViewStudentForAddMultipleAttendance = "view.attendance.for.add.attendance"
	AddLeaveRequest                     = "add.leave.request"
	EditLeaveRequest                    = "edit.leave.request/:id"
	EditStatusLeaveRequest              = "edit.status.leave.request/:id"
	DeleteLeaveRequest                  = "delete.leave.request/:id"
	ApproveLeave                        = "approve.leave/:id"
	AddLeaveNotPermission               = "add.leave.not.permission"

	// RoleHasPermission
	ViewRoleHasPermission   = "view.role.has.permission/:id"
	AddRoleHasPermission    = "add.role.has.permission"
	DeleteRoleHasPermission = "delete.role.has.permission"

	// Subject
	Viewsubject   = "view.subject"
	Addsubjec     = "add.subject"
	Editsubject   = "edit.subject/:id"
	ToggleSubject = "toggle.subject/:id"
	ImportExcel   = "import.subject.excell"

	// Major

	AddMajor                = "add.Major"
	EditMajor               = "edit.Major/:id"
	ViewMajorWithPagination = "view.major.pagination"
	ToggleMajor             = "Toggle.Major/:id"
	AddMajorPrice           = "add.Major.Price"
	UpdateMajorPrice        = "update.Major.Price/:id"
	ViewMajorPrice          = "view.Major.Price"

	AddMajorSubject    = "add.major.subject/:id"
	GetMajorSubject    = "view.major.subject/:id"
	UpdateMajorSubject = "Update.major.subject/:id"
	ToggleMajorSubject = "Toggle.major.subject/:id"
	RemoveMajorSubject = "Remove.major.subject/:id"

	GetClassSchedule          = "class/:id/schedule"
	GetClassAvailableSubjects = "class/:id/schedule/subjects"
	CreateClassSchedule       = "class/:id/schedule"
	ToggleClassSchedule       = "class-schedule/:id/toggle"

	UpdateUserClass = "update.user.class/:id"

	ViewGradeComponent = "view.grade.component"
	AddScore           = "add.score"
	AddScoreFromExcel  = "add.score.from.excell"
	ViewScore          = "view.score"
	ViewScoreReport    = "view.score.report"
	EditScore          = "edit.score/:id"
	ViewScoreByStudent = "view.score.by.student/:id"

	ViewTranscript = "view.transcript/:id"

	ViewProvince = "/location/province"
	ViewDistrict = "/location/district/:id"
	ViewCommune  = "/location/commune/:id"
	ViewVillage  = "/location/village/:id"

	ViewFeeSchedule      = "view.fee.schedule"
	AddFee               = "add.fee"
	ViewUserClass        = "view.user.class/:id"
	ViewSchoolarship     = "view.schoolarship"
	AddFeeTransaction    = "add.fee.transaction"
	PrintInvoice         = "print.invoice/:id"
	DeleteFeeTransaction = "delete.fee.transaction/:id"
	DeleteFee            = "delete.fee/:id"

	ViewIncomeCategory = "view.income.category"
	ViewIncome         = "view.income"
	AddIncome          = "add.income"
	DeleteIncome       = "delete.income/:id"

	ViewStudentCategory  = "view.student.category"
	AddStudentProfile    = "add.student.profile"
	ViewStudentProfile   = "view.student.profile/:id"
	UpdateStudentProfile = "update.student.profile/:id"

	AddStudentFamily    = "add.student.Family"
	ViewStudentFamily   = "view.student.Family/:id"
	UpdateStudentFamily = "update.student.Family/:id"

	AddStudentEducation    = "add.student.Education"
	ViewStudentEducation   = "view.student.Education/:id"
	UpdateStudentEducation = "update.student.Education/:id"

	ViewDocumnetType = "view.document.type"

	AddStudentDocument    = "add.student.Document"
	ViewStudentDocument   = "view.student.Document/:id"
	UpdateStudentDocument = "update.student.Document/:id"

	AddTeacherProfile    = "add.Teacher.Profile"
	ViewTeacherProfile   = "view.Teacher.Profile/:id"
	UpdateTeacherProfile = "update.Teacher.Profile"

	UpdateTeacherRate = "update.Teacher.Rate/:id"

	ViewStaft = "view.staft"

	ViewStudentStudyHistory = "view.student.study.history/:id"

	AddClassDetail    = "add.class.detail"
	ViewClassDetail   = "view.class.detail/:id"
	UpdateClassDetail = "updaste.class.detail/:id"

	ViewReportWeekSchedule         = "view.report.weed.schedule"
	ViewReportAcademicConfirmation = "view.report.academic.confirmation/:id"
	ViewReportTemporaryCertificate = "view.report.temporary.certificate/:id"

	AddMajorExam             = "add.major.exam"
	GetMajorExam             = "view.major.exam"
	UpdateMajorExam          = "update.major.exam/:id"
	ToggleMajorExam          = "toggle.major.exam/:id"
	RemoveMajorExam          = "delete.major.exam/:id"
	GetMajorExamForMajorExam = "view.major.exam.for.major.exam/:id"

	AddSchoolarship    = "add.schoolarship"
	UpdateSchoolarship = "update.schoolarhip/:id"
)
