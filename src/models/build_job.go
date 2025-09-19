package models

import (
	"fmt"
	"time"
)

type BuildJob struct {
	JobID           string      `json:"jobId"`
	ImageName       string      `json:"imageName"`
	Status          BuildStatus `json:"status"`
	StartedAt       time.Time   `json:"startedAt"`
	CompletedAt     *time.Time  `json:"completedAt,omitempty"`
	Error           string      `json:"error,omitempty"`
	WaitingRequests []string    `json:"waitingRequests"`
}

func NewBuildJob(jobID, imageName string) *BuildJob {
	return &BuildJob{
		JobID:           jobID,
		ImageName:       imageName,
		Status:          BuildStatusPending,
		StartedAt:       time.Now(),
		CompletedAt:     nil,
		Error:           "",
		WaitingRequests: []string{},
	}
}

func (bj *BuildJob) Validate() error {
	if bj.JobID == "" {
		return fmt.Errorf("job ID is required")
	}

	if bj.ImageName == "" {
		return fmt.Errorf("image name is required")
	}

	if !bj.Status.IsValid() {
		return fmt.Errorf("status must be valid enum value")
	}

	if bj.StartedAt.IsZero() {
		return fmt.Errorf("started at must be set")
	}

	if bj.Status.IsTerminal() && bj.CompletedAt == nil {
		return fmt.Errorf("completed at must be set for terminal states")
	}

	if !bj.Status.IsTerminal() && bj.CompletedAt != nil {
		return fmt.Errorf("completed at must not be set for non-terminal states")
	}

	return nil
}

func (bj *BuildJob) AddWaitingRequest(requestID string) {
	for _, existing := range bj.WaitingRequests {
		if existing == requestID {
			return
		}
	}
	bj.WaitingRequests = append(bj.WaitingRequests, requestID)
}

func (bj *BuildJob) RemoveWaitingRequest(requestID string) {
	for i, existing := range bj.WaitingRequests {
		if existing == requestID {
			bj.WaitingRequests = append(bj.WaitingRequests[:i], bj.WaitingRequests[i+1:]...)
			return
		}
	}
}

func (bj *BuildJob) TransitionTo(newStatus BuildStatus) error {
	if !bj.Status.CanTransitionTo(newStatus) {
		return fmt.Errorf("cannot transition from %s to %s", bj.Status, newStatus)
	}

	bj.Status = newStatus

	if newStatus.IsTerminal() {
		now := time.Now()
		bj.CompletedAt = &now
	}

	return nil
}

func (bj *BuildJob) MarkCompleted() error {
	return bj.TransitionTo(BuildStatusCompleted)
}

func (bj *BuildJob) MarkFailed(errorMsg string) error {
	bj.Error = errorMsg
	return bj.TransitionTo(BuildStatusFailed)
}

func (bj *BuildJob) MarkRunning() error {
	return bj.TransitionTo(BuildStatusRunning)
}

func (bj *BuildJob) GetWaitingRequestCount() int {
	return len(bj.WaitingRequests)
}