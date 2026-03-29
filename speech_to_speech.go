package runwayml

import "context"

type SpeechToSpeechMediaType string

const (
	MediaTypeAudio SpeechToSpeechMediaType = "audio"
	MediaTypeVideo SpeechToSpeechMediaType = "video"
)

type SpeechToSpeechMedia struct {
	Type SpeechToSpeechMediaType `json:"type"`
	Uri  string                  `json:"uri"`
}

func NewSpeechToSpeechMediaAudio(uri string) SpeechToSpeechMedia {
	return SpeechToSpeechMedia{
		Type: MediaTypeAudio,
		Uri:  uri,
	}
}

func NewSpeechToSpeechMediaVideo(uri string) SpeechToSpeechMedia {
	return SpeechToSpeechMedia{
		Type: MediaTypeVideo,
		Uri:  uri,
	}
}

type SpeechToSpeechRequest struct {
	Model                 AudioModel          `json:"model"` // "eleven_multilingual_sts_v2"
	Media                 SpeechToSpeechMedia `json:"media"`
	Voice                 Voice               `json:"voice"`
	RemoveBackgroundNoise bool                `json:"removeBackgroundNoise,omitempty"`
}

/*
SpeechToSpeech - Convert speech from one voice to another in audio or video.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1speech_to_speech/post
*/
func (a *Api) SpeechToSpeech(ctx context.Context, apiKey string, r SpeechToSpeechRequest) (taskID string, err error) {
	methodUrl := "/v1/speech_to_speech"
	if r.Model == "" {
		r.Model = ModelElevenMultilingualSTS2
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
