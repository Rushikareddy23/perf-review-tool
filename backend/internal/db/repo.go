// Repo: thin Repository over Postgres. Keeps SQL out of handlers.
package db

import (
	"context"
	"errors"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Repo struct{ Pool *pgxpool.Pool }

func New(p *pgxpool.Pool) *Repo { return &Repo{Pool: p} }

func (r *Repo) GetUserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var u domain.User
	var hash string
	err := r.Pool.QueryRow(ctx,
		`SELECT id, email, full_name, role, manager_id, job_title, created_at, password_hash
		   FROM users WHERE email=$1`, email,
	).Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.ManagerID, &u.JobTitle, &u.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", ErrNotFound
	}
	return u, hash, err
}

func (r *Repo) GetUser(ctx context.Context, id int64) (domain.User, error) {
	var u domain.User
	err := r.Pool.QueryRow(ctx,
		`SELECT id, email, full_name, role, manager_id, job_title, created_at FROM users WHERE id=$1`, id,
	).Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.ManagerID, &u.JobTitle, &u.CreatedAt)
	return u, err
}

func (r *Repo) ListGoalsForUser(ctx context.Context, userID int64) ([]domain.Goal, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, owner_id, type, title, description, target_value, status, due_date, progress, created_at
		   FROM goals WHERE owner_id=$1 ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Goal
	for rows.Next() {
		var g domain.Goal
		if err := rows.Scan(&g.ID, &g.OwnerID, &g.Type, &g.Title, &g.Description, &g.TargetValue,
			&g.Status, &g.DueDate, &g.Progress, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

func (r *Repo) ListReportsFor(ctx context.Context, managerID int64) ([]domain.User, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT id, email, full_name, role, manager_id, job_title, created_at
		   FROM users WHERE manager_id=$1 ORDER BY full_name`, managerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.ManagerID, &u.JobTitle, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

func (r *Repo) CreateGoal(ctx context.Context, g *domain.Goal) error {
	return r.Pool.QueryRow(ctx,
		`INSERT INTO goals (owner_id, type, title, description, target_value, status, due_date, progress)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`,
		g.OwnerID, g.Type, g.Title, g.Description, g.TargetValue, g.Status, g.DueDate, g.Progress,
	).Scan(&g.ID, &g.CreatedAt)
}

func (r *Repo) UpdateGoalProgress(ctx context.Context, id int64, progress int, status domain.GoalStatus) (domain.Goal, error) {
	var g domain.Goal
	err := r.Pool.QueryRow(ctx,
		`UPDATE goals SET progress=$2, status=$3 WHERE id=$1
		 RETURNING id, owner_id, type, title, description, target_value, status, due_date, progress, created_at`,
		id, progress, status,
	).Scan(&g.ID, &g.OwnerID, &g.Type, &g.Title, &g.Description, &g.TargetValue,
		&g.Status, &g.DueDate, &g.Progress, &g.CreatedAt)
	return g, err
}

func (r *Repo) ListReviewsFor(ctx context.Context, employeeID int64) ([]domain.Review, error) {
	rows, err := r.Pool.Query(ctx,
		`SELECT r.id, r.employee_id, e.full_name, r.reviewer_id, m.full_name, r.template, r.status,
		        r.overall_rating, r.strengths, r.improvements, r.created_at, r.submitted_at
		   FROM reviews r
		   JOIN users e ON e.id=r.employee_id
		   JOIN users m ON m.id=r.reviewer_id
		  WHERE r.employee_id=$1 ORDER BY r.created_at DESC`, employeeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Review
	for rows.Next() {
		var rv domain.Review
		if err := rows.Scan(&rv.ID, &rv.EmployeeID, &rv.EmployeeName, &rv.ReviewerID, &rv.ReviewerName,
			&rv.Template, &rv.Status, &rv.OverallRating, &rv.Strengths, &rv.Improvements,
			&rv.CreatedAt, &rv.SubmittedAt); err != nil {
			return nil, err
		}
		out = append(out, rv)
	}
	return out, nil
}

func (r *Repo) CreateReview(ctx context.Context, rv *domain.Review) error {
	return r.Pool.QueryRow(ctx,
		`INSERT INTO reviews (employee_id, reviewer_id, template, status, overall_rating, strengths, improvements)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`,
		rv.EmployeeID, rv.ReviewerID, rv.Template, rv.Status, rv.OverallRating, rv.Strengths, rv.Improvements,
	).Scan(&rv.ID, &rv.CreatedAt)
}
