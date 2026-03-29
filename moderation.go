package runwayml

type PublicFigureThreshold string

const (
	PublicFigureThresholdAuto PublicFigureThreshold = "auto"
	PublicFigureThresholdLow  PublicFigureThreshold = "low"
)

type ContentModeration struct {
	PublicFigureThreshold PublicFigureThreshold `json:"publicFigureThreshold,omitempty"` // Accepted values:"auto", "low"
}

func NewContentModeration(p PublicFigureThreshold) *ContentModeration {
	return &ContentModeration{PublicFigureThreshold: p}
}
