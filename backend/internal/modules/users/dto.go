package users

type UpdateProfileRequest struct {
	FullName   string  `json:"full_name"`
	StudentID  *string `json:"student_id"`
	Major      *string `json:"major"`
	CohortYear *int16  `json:"cohort_year"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

type UpdatePreferencesRequest struct {
	Timezone          string `json:"timezone"`
	Theme             string `json:"theme"`
	WeekStart         string `json:"week_start"`
	ShowAcademicSpace bool   `json:"show_academic_space"`
	ShowOrgSpace      bool   `json:"show_org_space"`
}
