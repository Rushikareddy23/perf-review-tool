package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Rushikareddy23/perf-review-tool/backend/internal/db"
	"github.com/Rushikareddy23/perf-review-tool/backend/internal/domain"
	"github.com/Rushikareddy23/perf-review-tool/backend/internal/notifier"
	"github.com/Rushikareddy23/perf-review-tool/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Repo            *db.Repo
	TemplateFactory services.TemplateFactory
	GoalFactory     services.GoalFactory
	Bus             *notifier.Bus
	JWTSecret       []byte
}

func (s *Server) Routes(r *gin.Engine) {
	r.GET("/api/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.POST("/api/auth/login", s.handleLogin)

	auth := r.Group("/api", RequireAuth(s.JWTSecret))
	{
		auth.GET("/me", s.handleMe)
		auth.GET("/goals", s.handleListGoals)
		auth.POST("/goals", s.handleCreateGoal)
		auth.PATCH("/goals/:id", s.handleUpdateGoal)
		auth.GET("/reports", s.handleListReports)
		auth.GET("/users/:id/reviews", s.handleListReviews)
		auth.POST("/users/:id/reviews", s.handleCreateReview)
	}
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (s *Server) handleLogin(c *gin.Context) {
	var req loginReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, hash, err := s.Repo.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil || !CheckPassword(hash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	tok, err := IssueToken(s.JWTSecret, user.ID, string(user.Role), 60*time.Minute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access": tok, "user": user})
}

func (s *Server) handleMe(c *gin.Context) {
	uid, _ := c.Get(ContextUserID)
	user, err := s.Repo.GetUser(c.Request.Context(), uid.(int64))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (s *Server) handleListGoals(c *gin.Context) {
	uid, _ := c.Get(ContextUserID)
	goals, err := s.Repo.ListGoalsForUser(c.Request.Context(), uid.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": goals})
}

func (s *Server) handleCreateGoal(c *gin.Context) {
	var g domain.Goal
	if err := c.BindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uid, _ := c.Get(ContextUserID)
	g.OwnerID = uid.(int64)
	if g.Status == "" {
		g.Status = domain.GoalNotStarted
	}

	v, err := s.GoalFactory.ValidatorFor(g.Type)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := v.Validate(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.Repo.CreateGoal(c.Request.Context(), &g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, g)
}

type updateGoalReq struct {
	Progress int                `json:"progress"`
	Status   domain.GoalStatus  `json:"status"`
}

func (s *Server) handleUpdateGoal(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req updateGoalReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Progress < 0 || req.Progress > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "progress must be 0-100"})
		return
	}
	g, err := s.Repo.UpdateGoalProgress(c.Request.Context(), id, req.Progress, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	switch req.Status {
	case domain.GoalCompleted:
		s.Bus.Publish(c.Request.Context(), notifier.GoalCompleted, notifier.Payload{Goal: &g})
	case domain.GoalAtRisk:
		s.Bus.Publish(c.Request.Context(), notifier.GoalAtRisk, notifier.Payload{Goal: &g})
	}
	c.JSON(http.StatusOK, g)
}

func (s *Server) handleListReports(c *gin.Context) {
	uid, _ := c.Get(ContextUserID)
	reports, err := s.Repo.ListReportsFor(c.Request.Context(), uid.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": reports})
}

func (s *Server) handleListReviews(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	revs, err := s.Repo.ListReviewsFor(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": revs})
}

func (s *Server) handleCreateReview(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var rv domain.Review
	if err := c.BindJSON(&rv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uid, _ := c.Get(ContextUserID)
	rv.EmployeeID = id
	rv.ReviewerID = uid.(int64)
	rv.Status = domain.ReviewSubmitted

	tpl, err := s.TemplateFactory.For(rv.Template)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := tpl.Validate(&rv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.Repo.CreateReview(c.Request.Context(), &rv); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.Bus.Publish(c.Request.Context(), notifier.ReviewSubmitted, notifier.Payload{Review: &rv})
	c.JSON(http.StatusCreated, rv)
}

var _ = errors.New
