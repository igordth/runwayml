package runwayml

import (
	"context"
	"net/http"
)

const (
	BaseApiURL      = "https://api.dev.runwayml.com"
	Version20241106 = "2024-11-06"
)

type Api struct {
	httpClient *http.Client
}

func NewDefault() *Api {
	return &Api{httpClient: http.DefaultClient}
}

func New(httpClient *http.Client) *Api {
	return &Api{httpClient: httpClient}
}

type GenerationMethods interface {
	CharacterPerformance(ctx context.Context, apiKey string, r CharacterPerformanceRequest) (taskID string, err error)
	ImageToVideo(ctx context.Context, apiKey string, r ImageToVideoRequest) (taskID string, err error)
	SoundEffect(ctx context.Context, apiKey string, r SoundEffectRequest) (taskID string, err error)
	SpeechToSpeech(ctx context.Context, apiKey string, r SpeechToSpeechRequest) (taskID string, err error)
	TextToImage(ctx context.Context, apiKey string, r TextToVideoRequest) (taskID string, err error)
	TextToSpeech(ctx context.Context, apiKey string, r TextToSpeechRequest) (taskID string, err error)
	TextToVideo(ctx context.Context, apiKey string, r TextToVideoRequest) (taskID string, err error)
	VideoToVideo(ctx context.Context, apiKey string, r TextToVideoRequest) (taskID string, err error)
	VoiceDubbing(ctx context.Context, apiKey string, r VoiceDubbingRequest) (taskID string, err error)
	VoiceIsolation(ctx context.Context, apiKey string, r VoiceIsolationRequest) (taskID string, err error)
}

type TaskMethods interface {
	TaskDetail(ctx context.Context, apiKey, taskID string) (r *TaskDetailResponse, err error)
	TaskCancel(ctx context.Context, apiKey, taskID string) (ok bool, err error)
}
