package runwayml

import (
	"context"
)

type ImageToVideoRequest struct {
	Model             VideoModel         `json:"model"` // Accepted values: "gen4.5", "gen4_turbo", "gen3a_turbo", "veo3.1", "veo3.1_fast", "veo3"
	PromptImage       string             `json:"promptImage"`
	PromptText        string             `json:"promptText"`
	Duration          int                `json:"duration"` // Must be an integer from 2 to 10.
	Ratio             Ratio              `json:"ratio"`    // Accepted values: "1280:720", "720:1280", "1104:832", "960:960", "832:1104", "1584:672"
	Seed              *int               `json:"seed,omitempty"`
	ContentModeration *ContentModeration `json:"contentModeration,omitempty"`
}

var ImageToVideoModels = []VideoModel{
	ModelGen4_5,
	ModelGen4Turbo,
	ModelGen3aTurbo,
	ModelVeo3_1,
	ModelVeo3_1Fast,
	ModelVeo3,
}

var ImageToVideoRatio = []Ratio{
	Ratio1280x720,
	Ratio720x1280,
	Ratio1104x832,
	Ratio960x960,
	Ratio832x1104,
	Ratio1584x672,
}

/*
ImageToVideo - start a new task to generate a video from an image
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1image_to_video/post.
*/
func (a *Api) ImageToVideo(ctx context.Context, apiKey string, r ImageToVideoRequest) (taskID string, err error) {
	methodUrl := "/v1/image_to_video"
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
