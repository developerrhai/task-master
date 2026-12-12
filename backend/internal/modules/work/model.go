// Package work holds projects, parts, tasks, the engineering registers and planning.
package work

import (
	"time"

	"github.com/google/uuid"
)

// Models double as response bodies. Field tags: db = column, t:"date" = DATE kept as YYYY-MM-DD.

type User struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Email       string    `db:"email" json:"email"`
	Role        string    `db:"role" json:"role"`
	Department  string    `db:"department" json:"department"`
	Phone       string    `db:"phone" json:"phone"`
	NotifyEmail bool      `db:"notify_email" json:"notify_email"`
	Status      string    `db:"status" json:"status"`
	Capacity    float64   `db:"capacity" json:"capacity"`
}

type Project struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Code        string    `db:"code" json:"code"`
	Name        string    `db:"name" json:"name"`
	OwnerID     uuid.UUID `db:"owner_id" json:"owner_id"`
	Customer    string    `db:"customer" json:"customer"`
	Phase       string    `db:"phase" json:"phase"`
	StartDate   string    `db:"start_date" t:"date" json:"start_date"`
	DueDate     string    `db:"due_date" t:"date" json:"due_date"`
	Budget      float64   `db:"budget" json:"budget"`
	Rate        float64   `db:"rate" json:"rate"`
	Description string    `db:"description" json:"description"`
	Acceptance  string    `db:"acceptance" json:"acceptance"`
	Version     int       `db:"version" json:"version"`
}

// ItemDetails are the free-form engineering specifications of a part or assembly.
type ItemDetails struct {
	Material   string  `json:"material"`
	Drawing    string  `json:"drawing"`
	Source     string  `json:"source"`
	Process    string  `json:"process"`
	Tolerance  string  `json:"tolerance"`
	Finish     string  `json:"finish"`
	Weight     float64 `json:"weight"`
	Cost       float64 `json:"cost"`
	Supplier   string  `json:"supplier"`
	Inspection string  `json:"inspection"`
	Notes      string  `json:"notes"`
}

type Item struct {
	ID        uuid.UUID   `db:"id" json:"id"`
	ProjectID uuid.UUID   `db:"project_id" json:"project_id"`
	ParentID  *uuid.UUID  `db:"parent_id" json:"parent_id"`
	Code      string      `db:"code" json:"code"`
	Name      string      `db:"name" json:"name"`
	Type      string      `db:"type" json:"type"`
	Qty       float64     `db:"qty" json:"qty"`
	Unit      string      `db:"unit" json:"unit"`
	Rev       string      `db:"rev" json:"rev"`
	Status    string      `db:"status" json:"status"`
	Details   ItemDetails `db:"details" json:"details"`
	Version   int         `db:"version" json:"version"`
}

type Check struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type Task struct {
	ID          uuid.UUID   `db:"id" json:"id"`
	Code        string      `db:"code" json:"code"`
	Title       string      `db:"title" json:"title"`
	ProjectID   uuid.UUID   `db:"project_id" json:"project_id"`
	ItemID      *uuid.UUID  `db:"item_id" json:"item_id"`
	ParentID    *uuid.UUID  `db:"parent_id" json:"parent_id"`
	Type        string      `db:"type" json:"type"`
	OwnerID     uuid.UUID   `db:"owner_id" json:"owner_id"`
	ReviewerID  *uuid.UUID  `db:"reviewer_id" json:"reviewer_id"`
	Status      string      `db:"status" json:"status"`
	Priority    string      `db:"priority" json:"priority"`
	StartDate   string      `db:"start_date" t:"date" json:"start_date"`
	DueDate     string      `db:"due_date" t:"date" json:"due_date"`
	BaselineDue string      `db:"baseline_due" t:"date" json:"baseline_due"`
	Estimate    float64     `db:"estimate" json:"estimate"`
	ProgressPct int         `db:"progress_pct" json:"progress_pct"`
	Rev         string      `db:"rev" json:"rev"`
	URL         string      `db:"url" json:"url"`
	Approval    bool        `db:"approval" json:"approval"`
	ApprovedRev string      `db:"approved_rev" json:"approved_rev"`
	ApprovedBy  string      `db:"approved_by" json:"approved_by"`
	Stage       string      `db:"stage" json:"stage"`
	Discipline  string      `db:"discipline" json:"discipline"`
	Tags        string      `db:"tags" json:"tags"`
	Description string      `db:"description" json:"description"`
	Acceptance  string      `db:"acceptance" json:"acceptance"`
	Blocker     string      `db:"blocker" json:"blocker"`
	ReworkHold  bool        `db:"rework_hold" json:"rework_hold"`
	Checks      []Check     `db:"checks" json:"checks"`
	Deps        []uuid.UUID `db:"deps" json:"deps"`
	RecurringID *uuid.UUID  `db:"recurring_id" json:"recurring_id"`
	Version     int         `db:"version" json:"version"`
	CreatedAt   time.Time   `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at" json:"updated_at"`
	StartedAt   *time.Time  `db:"started_at" json:"started_at"`
	CompletedAt *time.Time  `db:"completed_at" json:"completed_at"`
	StatusAt    time.Time   `db:"status_at" json:"status_at"`

	// Computed for responses.
	Actual   float64  `db:"-" json:"actual"`
	Progress int      `db:"-" json:"progress"`
	Gate     []string `db:"-" json:"gate"`
	CheckIn  *CheckIn `db:"-" json:"check_in"`
}

type CheckIn struct {
	At         time.Time `json:"at"`
	By         string    `json:"by"`
	Confidence string    `json:"confidence"`
	Done       string    `json:"done"`
	Next       string    `json:"next"`
	Blocker    string    `json:"blocker"`
}

type Log struct {
	ID     uuid.UUID `db:"id" json:"id"`
	TaskID uuid.UUID `db:"task_id" json:"task_id"`
	UserID uuid.UUID `db:"user_id" json:"user_id"`
	Date   string    `db:"work_date" t:"date" json:"date"`
	Hours  float64   `db:"hours" json:"hours"`
	Note   string    `db:"note" json:"note"`
}

type Timer struct {
	ID        uuid.UUID `db:"id" json:"id"`
	TaskID    uuid.UUID `db:"task_id" json:"task_id"`
	UserID    uuid.UUID `db:"user_id" json:"user_id"`
	StartedAt time.Time `db:"started_at" json:"started_at"`
}

type Milestone struct {
	ID        uuid.UUID   `db:"id" json:"id"`
	ProjectID uuid.UUID   `db:"project_id" json:"project_id"`
	Title     string      `db:"title" json:"title"`
	OwnerID   uuid.UUID   `db:"owner_id" json:"owner_id"`
	DueDate   string      `db:"due_date" t:"date" json:"due_date"`
	Stage     string      `db:"stage" json:"stage"`
	Status    string      `db:"status" json:"status"`
	TaskIDs   []uuid.UUID `db:"task_ids" json:"task_ids"`
	Criteria  string      `db:"criteria" json:"criteria"`
	SignedBy  string      `db:"signed_by" json:"signed_by"`
}

type Risk struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	ProjectID   uuid.UUID  `db:"project_id" json:"project_id"`
	TaskID      *uuid.UUID `db:"task_id" json:"task_id"`
	Title       string     `db:"title" json:"title"`
	OwnerID     uuid.UUID  `db:"owner_id" json:"owner_id"`
	DueDate     string     `db:"due_date" t:"date" json:"due_date"`
	Category    string     `db:"category" json:"category"`
	Probability int        `db:"probability" json:"probability"`
	Impact      int        `db:"impact" json:"impact"`
	Blocking    bool       `db:"blocking" json:"blocking"`
	Status      string     `db:"status" json:"status"`
	Description string     `db:"description" json:"description"`
	Mitigation  string     `db:"mitigation" json:"mitigation"`
}

type Change struct {
	ID         uuid.UUID `db:"id" json:"id"`
	ProjectID  uuid.UUID `db:"project_id" json:"project_id"`
	ItemID     uuid.UUID `db:"item_id" json:"item_id"`
	Title      string    `db:"title" json:"title"`
	OwnerID    uuid.UUID `db:"owner_id" json:"owner_id"`
	DueDate    string    `db:"due_date" t:"date" json:"due_date"`
	FromRev    string    `db:"from_rev" json:"from_rev"`
	ToRev      string    `db:"to_rev" json:"to_rev"`
	Priority   string    `db:"priority" json:"priority"`
	Cost       float64   `db:"cost" json:"cost"`
	Days       int       `db:"days" json:"days"`
	Reason     string    `db:"reason" json:"reason"`
	ImpactText string    `db:"impact_text" json:"impact_text"`
	Evidence   string    `db:"evidence" json:"evidence"`
	Status     string    `db:"status" json:"status"`
	DecidedBy  string    `db:"decided_by" json:"decided_by"`
}

type Document struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	ProjectID  uuid.UUID  `db:"project_id" json:"project_id"`
	ItemID     *uuid.UUID `db:"item_id" json:"item_id"`
	TaskID     *uuid.UUID `db:"task_id" json:"task_id"`
	Title      string     `db:"title" json:"title"`
	OwnerID    uuid.UUID  `db:"owner_id" json:"owner_id"`
	Type       string     `db:"type" json:"type"`
	Number     string     `db:"number" json:"number"`
	Rev        string     `db:"rev" json:"rev"`
	URL        string     `db:"url" json:"url"`
	Status     string     `db:"status" json:"status"`
	Notes      string     `db:"notes" json:"notes"`
	ReviewedBy string     `db:"reviewed_by" json:"reviewed_by"`
}

type Template struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Type        string    `db:"type" json:"type"`
	Estimate    float64   `db:"estimate" json:"estimate"`
	Duration    int       `db:"duration" json:"duration"`
	Approval    bool      `db:"approval" json:"approval"`
	Description string    `db:"description" json:"description"`
	Acceptance  string    `db:"acceptance" json:"acceptance"`
	Checks      []string  `db:"checks" json:"checks"`
}

type Recurring struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	Name         string     `db:"name" json:"name"`
	TemplateID   uuid.UUID  `db:"template_id" json:"template_id"`
	ProjectID    uuid.UUID  `db:"project_id" json:"project_id"`
	OwnerID      uuid.UUID  `db:"owner_id" json:"owner_id"`
	ReviewerID   *uuid.UUID `db:"reviewer_id" json:"reviewer_id"`
	NextDate     string     `db:"next_date" t:"date" json:"next_date"`
	IntervalDays int        `db:"interval_days" json:"interval_days"`
	AllowOverlap bool       `db:"allow_overlap" json:"allow_overlap"`
	Active       bool       `db:"active" json:"active"`
	LastTaskID   *uuid.UUID `db:"last_task_id" json:"last_task_id"`
	LastRun      string     `db:"last_run" t:"date" json:"last_run"`
	Error        string     `db:"error" json:"error"`
}

type ViewConfig struct {
	Query   string `json:"q"`
	Project string `json:"project"`
	Owner   string `json:"owner"`
	Status  string `json:"status"`
	Type    string `json:"type"`
	Sort    string `json:"sort"`
	Due     string `json:"due"`
}

type SavedView struct {
	ID     uuid.UUID  `db:"id" json:"id"`
	UserID uuid.UUID  `db:"user_id" json:"user_id"`
	Name   string     `db:"name" json:"name"`
	Config ViewConfig `db:"config" json:"config"`
}

type Notification struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Key       string    `db:"dedup_key" json:"-"`
	TaskID    uuid.UUID `db:"task_id" json:"task_id"`
	UserID    uuid.UUID `db:"user_id" json:"user_id"`
	Kind      string    `db:"kind" json:"kind"`
	Code      string    `db:"code" json:"code"`
	Message   string    `db:"message" json:"message"`
	Read      bool      `db:"read" json:"read"`
	Delivery  string    `db:"delivery" json:"delivery"`
	CreatedAt time.Time `db:"created_at" json:"at"`
}

type Activity struct {
	ID        uuid.UUID `db:"id" json:"id"`
	By        string    `db:"by_name" json:"by"`
	Action    string    `db:"action" json:"action"`
	Ref       string    `db:"ref" json:"ref"`
	CreatedAt time.Time `db:"created_at" json:"at"`
}

type Event struct {
	ID        uuid.UUID `db:"id" json:"id"`
	TaskID    uuid.UUID `db:"task_id" json:"task_id"`
	Kind      string    `db:"kind" json:"kind"`
	By        string    `db:"by_name" json:"by"`
	Text      string    `db:"text" json:"text"`
	Data      CheckIn   `db:"data" json:"data"`
	CreatedAt time.Time `db:"created_at" json:"at"`
}

type File struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	TaskID     uuid.UUID  `db:"task_id" json:"task_id"`
	Name       string     `db:"name" json:"name"`
	Size       int64      `db:"size" json:"size"`
	FromID     uuid.UUID  `db:"from_id" json:"from_id"`
	ToID       uuid.UUID  `db:"to_id" json:"to_id"`
	Note       string     `db:"note" json:"note"`
	ReceivedAt *time.Time `db:"received_at" json:"received_at"`
	CreatedAt  time.Time  `db:"created_at" json:"at"`
}

type Automation struct {
	Enabled      bool `json:"enabled"`
	AutoStart    bool `json:"auto_start"`
	AutoReview   bool `json:"auto_review"`
	AutoComplete bool `json:"auto_complete"`
	DueSoon      int  `json:"due_soon" validate:"min=0,max=30"`
	EscalateDays int  `json:"escalate_days" validate:"min=1,max=30"`
}

type Tracking struct {
	ReviewHours int `json:"review_hours" validate:"min=1,max=1000"`
	StaleDays   int `json:"stale_days" validate:"min=1,max=1000"`
	WIP         int `json:"wip" validate:"min=1,max=1000"`
}

type Settings struct {
	Automation Automation `json:"automation"`
	Tracking   Tracking   `json:"tracking"`
}

// DefaultSettings applies to a company that has not changed its rules.
func DefaultSettings() Settings {
	return Settings{
		Automation: Automation{Enabled: true, AutoStart: true, AutoReview: true, AutoComplete: true, DueSoon: 2, EscalateDays: 3},
		Tracking:   Tracking{ReviewHours: 48, StaleDays: 3, WIP: 5},
	}
}
