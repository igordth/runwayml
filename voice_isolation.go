package runwayml

import "context"

type VoiceIsolationRequest struct {
	Model    AudioModel `json:"model"` // "eleven_voice_isolation"
	AudioURI string     `json:"audioUri"`
}

/*
VoiceIsolation - Isolate voice from background audio.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1voice_isolation/post
*/
func (a *Api) VoiceIsolation(ctx context.Context, apiKey string, r VoiceIsolationRequest) (taskID string, err error) {
	methodUrl := "/v1/voice_isolation"
	if r.Model == "" {
		r.Model = ModelElevenVoiceIsolation
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
