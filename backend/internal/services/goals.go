// Factory pattern for goal validators — each goal type has its own
// validation rules.
package services

import (
	"errors"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/domain"
)

type GoalValidator interface {
	Validate(g *domain.Goal) error
}

type kpiValidator struct{}

func (kpiValidator) Validate(g *domain.Goal) error {
	if g.TargetValue == "" {
		return errors.New("KPI goals require a target_value")
	}
	if len(g.Title) < 5 {
		return errors.New("KPI title too short")
	}
	return nil
}

type projectValidator struct{}

func (projectValidator) Validate(g *domain.Goal) error {
	if g.DueDate == nil {
		return errors.New("project goals require a due_date")
	}
	return nil
}

type learningValidator struct{}

func (learningValidator) Validate(g *domain.Goal) error {
	if len(g.Description) < 20 {
		return errors.New("learning goals need a description of >= 20 chars")
	}
	return nil
}

type behavioralValidator struct{}

func (behavioralValidator) Validate(g *domain.Goal) error {
	if len(g.Title) < 8 {
		return errors.New("behavioral goal title too short")
	}
	return nil
}

type GoalFactory struct{}

func (GoalFactory) ValidatorFor(t domain.GoalType) (GoalValidator, error) {
	switch t {
	case domain.GoalKPI:
		return kpiValidator{}, nil
	case domain.GoalProject:
		return projectValidator{}, nil
	case domain.GoalLearning:
		return learningValidator{}, nil
	case domain.GoalBehavioral:
		return behavioralValidator{}, nil
	default:
		return nil, errors.New("unknown goal type")
	}
}
