package runwayml

import (
	"context"
)

type TextToVideoRequest struct {
	Model             VideoModel         `json:"model"` // Accepted values:"gen4.5", "veo3.1", "veo3.1_fast", "veo3"
	PromptText        string             `json:"promptText"`
	Ratio             Ratio              `json:"ratio"`    // Accepted values:"1280:720", "720:1280"
	Duration          int                `json:"duration"` // Must be an integer from 2 to 10.
	Seed              *int               `json:"seed,omitempty"`
	ContentModeration *ContentModeration `json:"contentModeration,omitempty"`
}

var TextToVideoModels = []VideoModel{
	ModelGen4_5,
	ModelVeo3_1,
	ModelVeo3_1Fast,
	ModelVeo3,
}

var TextToVideoRatio = []Ratio{
	Ratio1280x720,
	Ratio720x1280,
}

/*
TextToVideo - This endpoint will start a new task to generate a video from a text prompt.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1text_to_video/post.
*/
func (a *Api) TextToVideo(ctx context.Context, apiKey string, r TextToVideoRequest) (taskID string, err error) {
	methodUrl := "/v1/text_to_video"
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
