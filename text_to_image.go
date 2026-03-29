package runwayml

import "context"

type ReferenceImage struct {
	Uri string `json:"uri"`
	Tag string `json:"tag,omitempty"` // [ 3 .. 16 ] characters ^[a-z][a-z0-9_]+$
}

type TextToImageRequest struct {
	Model             VideoModel         `json:"model"` // Accepted values:"gen4_image_turbo", "gen4_image", "gemini_2.5_flash"
	PromptText        string             `json:"promptText"`
	Ratio             Ratio              `json:"ratio"` // Accepted values:"1024:1024", "1080:1080", "1168:880", "1360:768", "1440:1080", "1080:1440", "1808:768", "1920:1080", "1080:1920", "2112:912", "1280:720", "720:1280", "720:720", "960:720", "720:960", "1680:720"
	ReferenceImages   []ReferenceImage   `json:"referenceImages"`
	Seed              *int               `json:"seed,omitempty"`
	ContentModeration *ContentModeration `json:"contentModeration,omitempty"`
}

var TextToImageModels = []ImageModel{
	ModelGen4ImageTurbo,
	ModelGen4Image,
	ModelGemini2_5Flash,
}

var TextToImageRatio = []Ratio{
	Ratio1024x1024,
	Ratio1080x1080,
	Ratio1168x880,
	Ratio1360x768,
	Ratio1440x1080,
	Ratio1080x1440,
	Ratio1808x768,
	Ratio1920x1080,
	Ratio1080x1920,
	Ratio2112x912,
	Ratio1280x720,
	Ratio720x1280,
	Ratio720x720,
	Ratio960x720,
	Ratio720x960,
	Ratio1680x720,
}

/*
TextToImage - This endpoint will start a new task to generate images from text and/or image(s).
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1text_to_image/post.
*/
func (a *Api) TextToImage(ctx context.Context, apiKey string, r TextToVideoRequest) (taskID string, err error) {
	methodUrl := "/v1/text_to_image"
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
