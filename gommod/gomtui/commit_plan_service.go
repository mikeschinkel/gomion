package gomtui

import (
	"context"
	"fmt"
	"log/slog"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// CommitPlanService manages CommitPlan instances as a registry/service.
// Ensures only ONE instance per repo exists in memory, shared across all viewers.
type CommitPlanService struct {
	plans   map[dt.DirPath]*gompkg.CommitPlan // Registry: one instance per repo
	ctx     context.Context
	logger  *slog.Logger
}

// NewCommitPlanService creates a new CommitPlanService
func NewCommitPlanService(ctx context.Context, logger *slog.Logger) *CommitPlanService {
	return &CommitPlanService{
		plans:  make(map[dt.DirPath]*gompkg.CommitPlan),
		ctx:    ctx,
		logger: logger,
	}
}

// GetOrLoad returns THE CommitPlan instance for this repo (creating/loading if needed).
// Always returns the same pointer for the same repoRoot - guarantees single instance.
func (s *CommitPlanService) GetOrLoad(repoRoot dt.DirPath, args gomcfg.CommitPlanV1Args) (plan *gompkg.CommitPlan, err error) {
	var exists bool
	var cfgPlan gomcfg.CommitPlanV1

	// Check registry first
	plan, exists = s.plans[repoRoot]
	if exists {
		s.logger.Debug("CommitPlanService.GetOrLoad: returning cached plan",
			"repo_root", repoRoot)
		goto end
	}

	// Try to load from disk
	cfgPlan, err = gomcfg.LoadCommitPlanV1(s.ctx, string(repoRoot), args)
	if err != nil {
		// Create new if doesn't exist (common case for new repos)
		s.logger.Info("CommitPlanService.GetOrLoad: creating new plan (no saved plan)",
			"repo_root", repoRoot)
		plan = gompkg.NewCommitPlan(repoRoot, 0)
		plan.CommitScope = args.CommitScope
		plan.ModulePath = args.ModulePath
		s.plans[repoRoot] = plan
		err = nil
		goto end
	}

	// Parse config to runtime model
	plan, err = gompkg.ParseCommitPlan(cfgPlan)
	if err != nil {
		s.logger.Error("CommitPlanService.GetOrLoad: failed to parse plan",
			"repo_root", repoRoot,
			"error", err)
		goto end
	}

	// Store in registry
	s.logger.Info("CommitPlanService.GetOrLoad: loaded and cached plan",
		"repo_root", repoRoot)
	s.plans[repoRoot] = plan

end:
	return plan, err
}

// Save persists the CommitPlan for the given repo.
// Returns a tea.Cmd that performs the save and optionally shows alert.
func (s *CommitPlanService) Save(repoRoot dt.DirPath, modulePath dt.RelDirPath, showAlert bool) tea.Cmd {
	var plan *gompkg.CommitPlan
	var exists bool

	// Get plan from registry
	plan, exists = s.plans[repoRoot]
	if !exists {
		// Nothing to save - no plan in registry
		s.logger.Warn("CommitPlanService.Save: no plan in registry",
			"repo_root", repoRoot)
		return nil
	}

	// Debug: Log whether CommitReview is present
	hasReview := plan.CommitReview != nil
	numBatches := 0
	if hasReview {
		numBatches = len(plan.CommitReview.Batches)
	}
	s.logger.Info("CommitPlanService.Save: about to save",
		"repo_root", repoRoot,
		"has_commit_review", hasReview,
		"num_batches", numBatches)

	// Return command that performs the save
	return func() tea.Msg {
		var err error

		err = plan.ToConfigV1().Save(repoRoot)
		if err != nil {
			s.logger.Error("CommitPlanService.Save: failed to save",
				"repo_root", repoRoot,
				"module_path", modulePath,
				"error", err)
			return onErrorMsg{
				msg: fmt.Sprintf("Saving commit plan to %s", repoRoot),
				err: err,
			}
		}

		s.logger.Info("CommitPlanService.Save: saved successfully",
			"repo_root", repoRoot,
			"module_path", modulePath)

		return commitPlanSavedMsg{
			repoRoot:  repoRoot,
			showAlert: showAlert,
		}
	}
}

// commitPlanSavedMsg is sent after successful save
type commitPlanSavedMsg struct {
	repoRoot  dt.DirPath
	showAlert bool
}
