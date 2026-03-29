package runwayml

import "context"

type CharacterType string

const (
	CharacterTypeImage CharacterType = "image"
	CharacterTypeVideo CharacterType = "video"
)

type Character struct {
	Type CharacterType `json:"type"`
	Uri  string        `json:"uri"`
}

func NewCharacterVideo(uri string) Character {
	return Character{
		Type: CharacterTypeVideo,
		Uri:  uri,
	}
}

func NewCharacterImage(uri string) Character {
	return Character{
		Type: CharacterTypeImage,
		Uri:  uri,
	}
}

type CharacterReference struct {
	Type CharacterType `json:"type"` // This field must be set to the exact value video
	Uri  string        `json:"uri"`
}

func NewCharacterReference(uri string) CharacterReference {
	return CharacterReference{
		Type: CharacterTypeVideo,
		Uri:  uri,
	}
}

type CharacterPerformanceRequest struct {
	Model               VideoModel         `json:"model"` // always "act_two"
	Character           Character          `json:"character"`
	Reference           CharacterReference `json:"reference"`
	Seed                *int               `json:"seed,omitempty"`
	BodyControl         bool               `json:"bodyControl,omitempty"`
	ExpressionIntensity int                `json:"expressionIntensity,omitempty"` // Default:3. An integer between 1 and 5 (inclusive)
	Ratio               Ratio              `json:"ratio,omitempty"`               // Accepted values:"1280:720", "720:1280", "960:960", "1104:832", "832:1104", "1584:672"
	ContentModeration   *ContentModeration `json:"contentModeration,omitempty"`
}

var CharacterPerformanceRatio = []Ratio{
	Ratio1280x720,
	Ratio720x1280,
	Ratio960x960,
	Ratio1104x832,
	Ratio832x1104,
	Ratio1584x672,
}

/*
CharacterPerformance - Control a character's facial expressions and body movements using a reference video.
See more details https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1character_performance/post
*/
func (a *Api) CharacterPerformance(ctx context.Context, apiKey string, r CharacterPerformanceRequest) (taskID string, err error) {
	methodUrl := "/v1/character_performance"
	if r.Model == "" {
		r.Model = ModelActTwo
	}
	return a.taskCreateRequest(ctx, apiKey, methodUrl, r)
}
