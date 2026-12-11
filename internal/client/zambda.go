package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
)

type TriggerMethod string

const (
	TriggerMethodAuthenticated   TriggerMethod = "http_auth"
	TriggerMethodUnauthenticated TriggerMethod = "http_open"
	TriggerMethodSubscription    TriggerMethod = "subscription"
	TriggerMethodCron            TriggerMethod = "cron"
)

type Runtime string

const (
	RuntimeNodejs22  Runtime = "nodejs22.x"
	RuntimeNodejs24  Runtime = "nodejs24.x"
	RuntimeNodejs26  Runtime = "nodejs26.x"
	RuntimePython315 Runtime = "python3.15"
	RuntimePython314 Runtime = "python3.14"
	RuntimePython313 Runtime = "python3.13"
	RuntimePython312 Runtime = "python3.12"
	RuntimeJava25    Runtime = "java25"
	RuntimeDotnet10  Runtime = "dotnet10"
	RuntimeRuby40    Runtime = "ruby4.0"
	RuntimeRuby34    Runtime = "ruby3.4"
)

// ValidRuntimes must match the runtimes the Oystehr Zambda API accepts when
// a Zambda Function is created or updated.
var ValidRuntimes = []string{
	string(RuntimeNodejs22),
	string(RuntimeNodejs24),
	string(RuntimeNodejs26),
	string(RuntimePython315),
	string(RuntimePython314),
	string(RuntimePython313),
	string(RuntimePython312),
	string(RuntimeJava25),
	string(RuntimeDotnet10),
	string(RuntimeRuby40),
	string(RuntimeRuby34),
}

type ZambdaSchedule struct {
	Expression  *string      `json:"expression"`
	Start       *string      `json:"start,omitempty"`
	End         *string      `json:"end,omitempty"`
	RetryPolicy *RetryPolicy `json:"retryPolicy,omitempty"`
}

type RetryPolicy struct {
	MaximumEventAge *int64 `json:"maximumEventAge,omitempty"`
	MaximumRetry    *int64 `json:"maximumRetry,omitempty"`
}

type ZambdaFunction struct {
	ID               *string         `json:"id"`
	Name             *string         `json:"name"`
	Runtime          *Runtime        `json:"runtime,omitempty"`
	MemorySize       *int32          `json:"memorySize,omitempty"`
	TimeoutInSeconds *int32          `json:"timeoutInSeconds,omitempty"`
	TriggerMethod    *TriggerMethod  `json:"triggerMethod,omitempty"`
	Schedule         *ZambdaSchedule `json:"schedule,omitempty"`
	Raw              *bool           `json:"raw,omitempty"`
	Status           *string         `json:"status,omitempty"`
	FileInfo         *FileInfo       `json:"fileInfo,omitempty"`
	// No omitempty: the API distinguishes an absent executionRoleId (leave unchanged)
	// from an explicit null (clear the role), so nil must be marshaled as null.
	ExecutionRoleID *string `json:"executionRoleId"`
}

type FileInfo struct {
	Name         *string `json:"name,omitempty"`
	Size         *int64  `json:"size,omitempty"`
	LastModified *string `json:"lastModified,omitempty"`
	Checksum     *string `json:"checksum,omitempty"`
}

const (
	zambdaBaseURL = "https://zambda-api.zapehr.com/v1/zambda"
)

type zambdaClient struct {
	config *ClientConfig
}

func newZambdaClient(config *ClientConfig) *zambdaClient {
	return &zambdaClient{config}
}

func (c *zambdaClient) CreateZambda(ctx context.Context, zambda *ZambdaFunction) (*ZambdaFunction, error) {
	url := zambdaBaseURL

	body, err := json.Marshal(zambda)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal ZambdaFunction: %w", err)
	}

	responseBody, err := request(ctx, c.config, http.MethodPost, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create ZambdaFunction: %w", err)
	}

	var createdZambda ZambdaFunction
	if err := json.Unmarshal(responseBody, &createdZambda); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &createdZambda, nil
}

func (c *zambdaClient) GetZambda(ctx context.Context, id string) (*ZambdaFunction, error) {
	url := fmt.Sprintf("%s/%s", zambdaBaseURL, id)

	responseBody, err := request(ctx, c.config, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get ZambdaFunction: %w", err)
	}

	var zambda ZambdaFunction
	if err := json.Unmarshal(responseBody, &zambda); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &zambda, nil
}

func (c *zambdaClient) UpdateZambda(ctx context.Context, id string, zambda *ZambdaFunction) (*ZambdaFunction, error) {
	url := fmt.Sprintf("%s/%s", zambdaBaseURL, id)

	body, err := json.Marshal(zambda)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal ZambdaFunction: %w", err)
	}

	responseBody, err := request(ctx, c.config, http.MethodPatch, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to update ZambdaFunction: %w", err)
	}

	var updatedZambda ZambdaFunction
	if err := json.Unmarshal(responseBody, &updatedZambda); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &updatedZambda, nil
}

func (c *zambdaClient) DeleteZambda(ctx context.Context, id string) error {
	url := fmt.Sprintf("%s/%s", zambdaBaseURL, id)

	_, err := request(ctx, c.config, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to delete ZambdaFunction: %w", err)
	}

	return nil
}

func (c *zambdaClient) UploadZambdaSource(ctx context.Context, id string, source string) error {
	url := fmt.Sprintf("%s/%s/s3-upload", zambdaBaseURL, id)

	filename := path.Base(source)

	body, err := json.Marshal(map[string]string{"filename": filename})
	if err != nil {
		return fmt.Errorf("failed to marshal upload request: %w", err)
	}

	responseBody, err := request(ctx, c.config, http.MethodPost, url, body)
	if err != nil {
		return fmt.Errorf("failed to initiate Zambda source upload: %w", err)
	}

	var uploadInfo struct {
		SignedUrl string `json:"signedUrl"`
	}
	if err := json.Unmarshal(responseBody, &uploadInfo); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return uploadToS3(ctx, uploadInfo.SignedUrl, source)
}
