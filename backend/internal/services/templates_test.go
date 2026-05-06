package services

import (
	"strings"
	"testing"
	"time"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/domain"
)

func TestQuarterlyValidatesRating(t *testing.T) {
	tpl, _ := TemplateFactory{}.For(domain.TemplateQuarterly)
	r := &domain.Review{OverallRating: 6, Strengths: strings.Repeat("a", 30)}
	if err := tpl.Validate(r); err == nil {
		t.Errorf("expected error for rating > 5")
	}
}

func TestAnnualNeedsLongerStrengths(t *testing.T) {
	tpl, _ := TemplateFactory{}.For(domain.TemplateAnnual)
	r := &domain.Review{OverallRating: 4, Strengths: "short", Improvements: strings.Repeat("a", 100)}
	if err := tpl.Validate(r); err == nil {
		t.Errorf("expected error: short strengths")
	}
	r.Strengths = strings.Repeat("a", 100)
	if err := tpl.Validate(r); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestPromotionRequiresHighRating(t *testing.T) {
	tpl, _ := TemplateFactory{}.For(domain.TemplatePromotion)
	r := &domain.Review{OverallRating: 3, Strengths: strings.Repeat("a", 200)}
	if err := tpl.Validate(r); err == nil {
		t.Errorf("expected error: low rating")
	}
}

func TestGoalFactoryValidatesKPI(t *testing.T) {
	v, _ := GoalFactory{}.ValidatorFor(domain.GoalKPI)
	g := &domain.Goal{Title: "Hi"}
	if err := v.Validate(g); err == nil {
		t.Errorf("expected error: missing target")
	}
	g.TargetValue = "10 PRs/qtr"
	g.Title = "Ship 10 PRs per quarter"
	if err := v.Validate(g); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestGoalFactoryValidatesProject(t *testing.T) {
	v, _ := GoalFactory{}.ValidatorFor(domain.GoalProject)
	g := &domain.Goal{Title: "Ship redesign"}
	if err := v.Validate(g); err == nil {
		t.Errorf("expected error: missing due date")
	}
	due := time.Now().Add(24 * time.Hour)
	g.DueDate = &due
	if err := v.Validate(g); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}
