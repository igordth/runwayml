package runwayml

import "context"

type SoundEffectRequest struct {
	Model      AudioModel `json:"model"` // "eleven_text_to_sound_v2"
	PromptText string     `json:"promptText"`
	Duration   float64    `json:"duration,omitempty"` // 0.5 - 30 sec
	Loop       bool       `json:"loop,omitempty"`
}

/*
SoundEffect - Generate sound effects from a text description.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1sound_effect/post
*/
func (a *Api) SoundEffect(ctx context.Context, apiKey string, r SoundEffectRequest) (taskID string, err error) {
	methodUrl := "/v1/sound_effect"
	if r.Model == "" {
		r.Model = ModelElevenTextToSoundV2
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
