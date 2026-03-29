package runwayml

import "context"

type ImageReferenceType string

const (
	ImageReferenceTypeImage ImageReferenceType = "image"
)

type ImageReference struct {
	Type ImageReferenceType `json:"type"` // must be set to the exact value image
	Uri  string             `json:"uri"`
}

func NewImageReference(uri string) ImageReference {
	return ImageReference{Type: ImageReferenceTypeImage, Uri: uri}
}

type VideoToVideoRequest struct {
	Model             VideoModel         `json:"model"` // gen4_aleph
	VideoUri          string             `json:"videoUri"`
	PromptText        string             `json:"promptText"`
	Seed              *int               `json:"seed,omitempty"`
	References        []ImageReference   `json:"references,omitempty"`
	ContentModeration *ContentModeration `json:"contentModeration,omitempty"`
}

/*
VideoToVideo - This endpoint will start a new task to generate a video from a video.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1video_to_video/post.
*/
func (a *Api) VideoToVideo(ctx context.Context, apiKey string, r TextToVideoRequest) (taskID string, err error) {
	methodUrl := "/v1/video_to_video"
	if r.Model == "" {
		r.Model = ModelGen4Aleph
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
