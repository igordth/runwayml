package runwayml

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func (a *Api) taskCreateRequest(ctx context.Context, apiKey, methodUrl string, r any) (taskID string, err error) {
	fullUrl := fmt.Sprintf("%s%s", BaseApiURL, methodUrl)

	reqJson, err := json.Marshal(r)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullUrl, bytes.NewBuffer(reqJson))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Runway-Version", Version20241106)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var task TaskCreateResponse
		if err := json.Unmarshal(body, &task); err != nil {
			return "", fmt.Errorf("failed to unmarshal response: %w", err)
		}
		return task.ID, nil
	default:
		var errRes ErrorResponse
		_ = json.Unmarshal(body, &errRes)
		if errRes.Error != "" {
			return "", errors.New(errRes.Error)
		}
		return "", fmt.Errorf("wrong http status code: %d", resp.StatusCode)
	}
}
