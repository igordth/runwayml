package runwayml

import "context"

type TargetLang string

const (
	LangEN  TargetLang = "en"
	LangHI  TargetLang = "hi"
	LangPT  TargetLang = "pt"
	LangZH  TargetLang = "zh"
	LangES  TargetLang = "es"
	LangFR  TargetLang = "fr"
	LangDE  TargetLang = "de"
	LangJA  TargetLang = "ja"
	LangAR  TargetLang = "ar"
	LangRU  TargetLang = "ru"
	LangKO  TargetLang = "ko"
	LangID  TargetLang = "id"
	LangIT  TargetLang = "it"
	LangNL  TargetLang = "nl"
	LangTR  TargetLang = "tr"
	LangPL  TargetLang = "pl"
	LangSV  TargetLang = "sv"
	LangFIL TargetLang = "fil"
	LangMS  TargetLang = "ms"
	LangRO  TargetLang = "ro"
	LangUK  TargetLang = "uk"
	LangEL  TargetLang = "el"
	LangCS  TargetLang = "cs"
	LangDA  TargetLang = "da"
	LangFI  TargetLang = "fi"
	LangBG  TargetLang = "bg"
	LangHR  TargetLang = "hr"
	LangSK  TargetLang = "sk"
	LangTA  TargetLang = "ta"
)

type VoiceDubbingRequest struct {
	Model               AudioModel `json:"model"` // "eleven_voice_dubbing"
	AudioURI            string     `json:"audioUri"`
	TargetLang          TargetLang `json:"targetLang"`
	DisableVoiceCloning bool       `json:"disableVoiceCloning,omitempty"`
	DropBackgroundAudio bool       `json:"dropBackgroundAudio,omitempty"`
	NumSpeakers         *int       `json:"numSpeakers,omitempty"`
}

/*
VoiceDubbing - This endpoint will start a new task to dub audio content to a target language.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1voice_dubbing/post
*/
func (a *Api) VoiceDubbing(ctx context.Context, apiKey string, r VoiceDubbingRequest) (taskID string, err error) {
	methodUrl := "/v1/voice_dubbing"
	if r.Model == "" {
		r.Model = ModelElevenVoiceDubbing
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
