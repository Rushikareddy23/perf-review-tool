// Strategy pattern: pluggable review templates.
// Each template knows what fields are required and the rating scale.
package services

import (
	"errors"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/domain"
)

var ErrInvalidReview = errors.New("invalid review")

type TemplateStrategy interface {
	Name() domain.ReviewTemplate
	RequiredFields() []string
	Validate(r *domain.Review) error
}

type quarterlyTemplate struct{}

func (q quarterlyTemplate) Name() domain.ReviewTemplate { return domain.TemplateQuarterly }
func (q quarterlyTemplate) RequiredFields() []string {
	return []string{"strengths", "improvements", "overall_rating"}
}
func (q quarterlyTemplate) Validate(r *domain.Review) error {
	if r.OverallRating < 1 || r.OverallRating > 5 {
		return errors.New("rating must be 1-5")
	}
	if len(r.Strengths) < 20 {
		return errors.New("strengths must be at least 20 characters for a quarterly review")
	}
	return nil
}

type annualTemplate struct{}

func (a annualTemplate) Name() domain.ReviewTemplate { return domain.TemplateAnnual }
func (a annualTemplate) RequiredFields() []string {
	return []string{"strengths", "improvements", "overall_rating"}
}
func (a annualTemplate) Validate(r *domain.Review) error {
	if r.OverallRating < 1 || r.OverallRating > 5 {
		return errors.New("rating must be 1-5")
	}
	if len(r.Strengths) < 50 {
		return errors.New("annual reviews require at least 50 characters of strengths")
	}
	if len(r.Improvements) < 50 {
		return errors.New("annual reviews require at least 50 characters of improvements")
	}
	return nil
}

type probationTemplate struct{}

func (p probationTemplate) Name() domain.ReviewTemplate { return domain.TemplateProbation }
func (p probationTemplate) RequiredFields() []string    { return []string{"overall_rating", "strengths"} }
func (p probationTemplate) Validate(r *domain.Review) error {
	if r.OverallRating < 1 || r.OverallRating > 5 {
		return errors.New("rating must be 1-5")
	}
	return nil
}

type promotionTemplate struct{}

func (p promotionTemplate) Name() domain.ReviewTemplate { return domain.TemplatePromotion }
func (p promotionTemplate) RequiredFields() []string {
	return []string{"strengths", "improvements", "overall_rating"}
}
func (p promotionTemplate) Validate(r *domain.Review) error {
	if r.OverallRating < 4 {
		return errors.New("promotion review requires rating >= 4")
	}
	if len(r.Strengths) < 100 {
		return errors.New("promotion reviews require at least 100 characters of strengths")
	}
	return nil
}

// Factory: pick the right strategy.
type TemplateFactory struct{}

func (f TemplateFactory) For(name domain.ReviewTemplate) (TemplateStrategy, error) {
	switch name {
	case domain.TemplateQuarterly:
		return quarterlyTemplate{}, nil
	case domain.TemplateAnnual:
		return annualTemplate{}, nil
	case domain.TemplateProbation:
		return probationTemplate{}, nil
	case domain.TemplatePromotion:
		return promotionTemplate{}, nil
	default:
		return nil, ErrInvalidReview
	}
}
