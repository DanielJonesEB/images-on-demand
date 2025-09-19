package models

import "fmt"

type BuildStatus string

const (
	BuildStatusPending   BuildStatus = "pending"
	BuildStatusRunning   BuildStatus = "running"
	BuildStatusCompleted BuildStatus = "completed"
	BuildStatusFailed    BuildStatus = "failed"
)

var validBuildStatuses = map[BuildStatus]bool{
	BuildStatusPending:   true,
	BuildStatusRunning:   true,
	BuildStatusCompleted: true,
	BuildStatusFailed:    true,
}

func (bs BuildStatus) IsValid() bool {
	return validBuildStatuses[bs]
}

func (bs BuildStatus) IsTerminal() bool {
	return bs == BuildStatusCompleted || bs == BuildStatusFailed
}

func (bs BuildStatus) IsPending() bool {
	return bs == BuildStatusPending
}

func (bs BuildStatus) IsRunning() bool {
	return bs == BuildStatusRunning
}

func (bs BuildStatus) IsCompleted() bool {
	return bs == BuildStatusCompleted
}

func (bs BuildStatus) IsFailed() bool {
	return bs == BuildStatusFailed
}

func (bs BuildStatus) String() string {
	return string(bs)
}

func ParseBuildStatus(s string) (BuildStatus, error) {
	status := BuildStatus(s)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid build status: %s", s)
	}
	return status, nil
}

func (bs BuildStatus) CanTransitionTo(next BuildStatus) bool {
	switch bs {
	case BuildStatusPending:
		return next == BuildStatusRunning
	case BuildStatusRunning:
		return next == BuildStatusCompleted || next == BuildStatusFailed
	case BuildStatusCompleted, BuildStatusFailed:
		return false
	default:
		return false
	}
}