package domain

import "time"

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleManager  Role = "manager"
	RoleEmployee Role = "employee"
)

type ReviewTemplate string

const (
	TemplateQuarterly  ReviewTemplate = "quarterly"
	TemplateAnnual     ReviewTemplate = "annual"
	TemplateProbation  ReviewTemplate = "probation"
	TemplatePromotion  ReviewTemplate = "promotion"
)

type GoalType string

const (
	GoalKPI       GoalType = "kpi"
	GoalProject   GoalType = "project"
	GoalLearning  GoalType = "learning"
	GoalBehavioral GoalType = "behavioral"
)

type GoalStatus string

const (
	GoalNotStarted GoalStatus = "not_started"
	GoalInProgress GoalStatus = "in_progress"
	GoalAtRisk     GoalStatus = "at_risk"
	GoalCompleted  GoalStatus = "completed"
)

type ReviewStatus string

const (
	ReviewDraft     ReviewStatus = "draft"
	ReviewSubmitted ReviewStatus = "submitted"
	ReviewApproved  ReviewStatus = "approved"
)

type User struct {
	ID         int64     `json:"id"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	Role       Role      `json:"role"`
	ManagerID  *int64    `json:"manager_id,omitempty"`
	JobTitle   string    `json:"job_title,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type Goal struct {
	ID          int64      `json:"id"`
	OwnerID     int64      `json:"owner_id"`
	OwnerName   string     `json:"owner_name,omitempty"`
	Type        GoalType   `json:"type"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	TargetValue string     `json:"target_value,omitempty"`
	Status      GoalStatus `json:"status"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Progress    int        `json:"progress"` // 0-100
	CreatedAt   time.Time  `json:"created_at"`
}

type Review struct {
	ID          int64          `json:"id"`
	EmployeeID  int64          `json:"employee_id"`
	EmployeeName string        `json:"employee_name,omitempty"`
	ReviewerID  int64          `json:"reviewer_id"`
	ReviewerName string        `json:"reviewer_name,omitempty"`
	Template    ReviewTemplate `json:"template"`
	Status      ReviewStatus   `json:"status"`
	OverallRating int          `json:"overall_rating"` // 1-5
	Strengths   string         `json:"strengths"`
	Improvements string        `json:"improvements"`
	CreatedAt   time.Time      `json:"created_at"`
	SubmittedAt *time.Time     `json:"submitted_at,omitempty"`
}
