package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"on-demand-container-registry/src/models"
)

type BuildResult struct {
	BuildID     string         `json:"buildId"`
	ImageName   string         `json:"imageName"`
	Tag         string         `json:"tag"`
	Digest      string         `json:"digest"`
	Manifest    *ImageManifest `json:"manifest"`
	BuildTime   time.Duration  `json:"buildTime"`
	ImageSize   int64          `json:"imageSize"`
	Error       error          `json:"error,omitempty"`
}

type RequestCoordinator struct {
	mu             sync.RWMutex
	activeBuildJobs map[string]*models.BuildJob
	buildCallbacks  map[string][]chan *BuildResult
}

func NewRequestCoordinator() *RequestCoordinator {
	return &RequestCoordinator{
		activeBuildJobs: make(map[string]*models.BuildJob),
		buildCallbacks:  make(map[string][]chan *BuildResult),
	}
}

func (rc *RequestCoordinator) GetOrCreateBuild(ctx context.Context, imageName string, buildFn func() (*BuildResult, error)) (*BuildResult, error) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if existingJob, exists := rc.activeBuildJobs[imageName]; exists {
		if existingJob.Status.IsCompleted() {
			delete(rc.activeBuildJobs, imageName)
		} else {
			resultChan := make(chan *BuildResult, 1)
			rc.buildCallbacks[imageName] = append(rc.buildCallbacks[imageName], resultChan)

			go func() {
				select {
				case <-resultChan:
					return
				case <-ctx.Done():
					rc.removeCallback(imageName, resultChan)
					return
				}
			}()

			result := <-resultChan
			return result, result.Error
		}
	}

	buildJob := models.NewBuildJob(generateBuildID(), imageName)
	buildJob.MarkRunning()

	rc.activeBuildJobs[imageName] = buildJob

	go func() {
		startTime := time.Now()
		result, err := buildFn()
		buildTime := time.Since(startTime)

		if result == nil {
			result = &BuildResult{
				BuildID:   buildJob.JobID,
				ImageName: imageName,
				BuildTime: buildTime,
			}
		}
		result.Error = err

		if err != nil {
			buildJob.MarkFailed(err.Error())
		} else {
			buildJob.MarkCompleted()
		}

		rc.NotifyBuildComplete(imageName, result, err)
	}()

	return rc.waitForBuild(ctx, imageName)
}

func (rc *RequestCoordinator) waitForBuild(ctx context.Context, imageName string) (*BuildResult, error) {
	resultChan := make(chan *BuildResult, 1)

	rc.buildCallbacks[imageName] = append(rc.buildCallbacks[imageName], resultChan)

	select {
	case result := <-resultChan:
		return result, result.Error
	case <-ctx.Done():
		rc.removeCallback(imageName, resultChan)
		return nil, ctx.Err()
	}
}

func (rc *RequestCoordinator) NotifyBuildComplete(imageName string, result *BuildResult, err error) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if callbacks, exists := rc.buildCallbacks[imageName]; exists {
		for _, callback := range callbacks {
			select {
			case callback <- result:
			default:
				close(callback)
			}
		}
		delete(rc.buildCallbacks, imageName)
	}

	if buildJob, exists := rc.activeBuildJobs[imageName]; exists {
		if buildJob.Status.IsTerminal() {
			delete(rc.activeBuildJobs, imageName)
		}
	}
}

func (rc *RequestCoordinator) GetPendingRequests(imageName string) int {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	if buildJob, exists := rc.activeBuildJobs[imageName]; exists {
		return buildJob.GetWaitingRequestCount()
	}

	if callbacks, exists := rc.buildCallbacks[imageName]; exists {
		return len(callbacks)
	}

	return 0
}

func (rc *RequestCoordinator) removeCallback(imageName string, targetChan chan *BuildResult) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if callbacks, exists := rc.buildCallbacks[imageName]; exists {
		for i, callback := range callbacks {
			if callback == targetChan {
				rc.buildCallbacks[imageName] = append(callbacks[:i], callbacks[i+1:]...)
				close(targetChan)
				return
			}
		}
	}
}

func (rc *RequestCoordinator) GetActiveBuildJobs() map[string]*models.BuildJob {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	jobs := make(map[string]*models.BuildJob)
	for name, job := range rc.activeBuildJobs {
		jobs[name] = job
	}
	return jobs
}

func generateBuildID() string {
	return fmt.Sprintf("build-%d", time.Now().UnixNano())
}