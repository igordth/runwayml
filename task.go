package runwayml

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type TaskCreateResponse struct {
	ID string `json:"id"`
}

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "PENDING"
	TaskStatusThrottled TaskStatus = "THROTTLED"
	TaskStatusCancelled TaskStatus = "CANCELLED"
	TaskStatusRunning   TaskStatus = "RUNNING"
	TaskStatusFailed    TaskStatus = "FAILED"
	TaskStatusSucceeded TaskStatus = "SUCCEEDED"
)

type TaskDetailResponse struct {
	ID          string     `json:"id"`
	Status      TaskStatus `json:"status"`
	CreatedAt   *time.Time `json:"createdAt"`
	Progress    *float64   `json:"progress"`
	Output      []string   `json:"output"`
	Failure     *string    `json:"failure"`
	FailureCode *string    `json:"failureCode"`
}

func (a *Api) TaskDetail(ctx context.Context, apiKey, taskID string) (r *TaskDetailResponse, err error) {
	methodUrl := "/v1/tasks/" + taskID
	fullUrl := fmt.Sprintf("%s%s", BaseApiURL, methodUrl)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Runway-Version", Version20241106)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var task TaskDetailResponse
		if err := json.Unmarshal(body, &task); err != nil {
			return nil, fmt.Errorf("failed to unmarshal response: %w", err)
		}
		return &task, nil
	default:
		var errRes ErrorResponse
		_ = json.Unmarshal(body, &errRes)
		if errRes.Error != "" {
			return nil, errors.New(errRes.Error)
		}
		return nil, fmt.Errorf("wrong http status code: %d", resp.StatusCode)
	}

}

func (a *Api) TaskCancel(ctx context.Context, apiKey, taskID string) (ok bool, err error) {
	methodUrl := "/v1/tasks/" + taskID
	fullUrl := fmt.Sprintf("%s%s", BaseApiURL, methodUrl)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fullUrl, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Runway-Version", Version20241106)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("wrong http status code: %d", resp.StatusCode)
	}
}
