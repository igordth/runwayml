package runwayml

import "context"

type TextToSpeechRequest struct {
	Model      AudioModel `json:"model"` // "eleven_multilingual_v2"
	PromptText string     `json:"promptText"`
	Voice      Voice      `json:"voice"`
}

/*
TextToSpeech - Generate speech from text using a preset voice.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1text_to_speech/post
*/
func (a *Api) TextToSpeech(ctx context.Context, apiKey string, r TextToSpeechRequest) (taskID string, err error) {
	methodUrl := "/v1/text_to_speech"
	if r.Model == "" {
		r.Model = ModelElevenMultilingualV2
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
