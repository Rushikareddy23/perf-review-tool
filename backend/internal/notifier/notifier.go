// Observer pattern: subscribers react to review/goal events.
// Has a stub SendGrid integration that's enabled when SENDGRID_API_KEY
// is set; otherwise it just logs.
package notifier

import (
	"context"
	"log"
	"os"
	"sync"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/domain"
)

type EventKind string

const (
	ReviewSubmitted EventKind = "review.submitted"
	ReviewApproved  EventKind = "review.approved"
	GoalCompleted   EventKind = "goal.completed"
	GoalAtRisk      EventKind = "goal.at_risk"
)

type Payload struct {
	Review *domain.Review
	Goal   *domain.Goal
	Actor  *domain.User
}

type Observer func(ctx context.Context, kind EventKind, p Payload)

type Bus struct {
	mu        sync.RWMutex
	observers map[EventKind][]Observer
}

func NewBus() *Bus { return &Bus{observers: map[EventKind][]Observer{}} }

func (b *Bus) Subscribe(kind EventKind, fn Observer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.observers[kind] = append(b.observers[kind], fn)
}

func (b *Bus) Publish(ctx context.Context, kind EventKind, p Payload) {
	b.mu.RLock()
	subs := append([]Observer(nil), b.observers[kind]...)
	b.mu.RUnlock()
	for _, fn := range subs {
		go func(f Observer) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("observer panic: %v", r)
				}
			}()
			f(ctx, kind, p)
		}(fn)
	}
}

// LogObserver always logs.
func LogObserver(_ context.Context, kind EventKind, p Payload) {
	if p.Review != nil {
		log.Printf("[event] %s: review_id=%d employee=%d", kind, p.Review.ID, p.Review.EmployeeID)
	}
	if p.Goal != nil {
		log.Printf("[event] %s: goal_id=%d owner=%d", kind, p.Goal.ID, p.Goal.OwnerID)
	}
}

// SendGridObserver sends an email via SendGrid if SENDGRID_API_KEY is set.
// In this demo it's a stub that logs what would be sent.
func SendGridObserver(_ context.Context, kind EventKind, p Payload) {
	apiKey := os.Getenv("SENDGRID_API_KEY")
	if apiKey == "" {
		log.Printf("[email-stub] would send %s email (SENDGRID_API_KEY not set)", kind)
		return
	}
	// In a real implementation:
	//   client := sendgrid.NewSendClient(apiKey)
	//   message := mail.NewSingleEmail(...)
	//   client.Send(message)
	log.Printf("[email] would call SendGrid with key=%s** for %s", apiKey[:4], kind)
	_ = p
}
