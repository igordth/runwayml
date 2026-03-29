package runwayml

type VoiceType string

const (
	VoiceTypeRunwayPreset VoiceType = "runway-preset"
)

type Voice struct {
	Type     VoiceType   `json:"type"`
	PresetID VoicePreset `json:"presetId"`
}

func NewVoice(presetID VoicePreset) *Voice {
	return &Voice{
		Type:     VoiceTypeRunwayPreset,
		PresetID: presetID,
	}
}

type VoicePreset string

const (
	VoicePresetMaya     VoicePreset = "Maya"
	VoicePresetArjun    VoicePreset = "Arjun"
	VoicePresetSerene   VoicePreset = "Serene"
	VoicePresetBernard  VoicePreset = "Bernard"
	VoicePresetBilly    VoicePreset = "Billy"
	VoicePresetMark     VoicePreset = "Mark"
	VoicePresetClint    VoicePreset = "Clint"
	VoicePresetMabel    VoicePreset = "Mabel"
	VoicePresetChad     VoicePreset = "Chad"
	VoicePresetLeslie   VoicePreset = "Leslie"
	VoicePresetEleanor  VoicePreset = "Eleanor"
	VoicePresetElias    VoicePreset = "Elias"
	VoicePresetElliot   VoicePreset = "Elliot"
	VoicePresetGrungle  VoicePreset = "Grungle"
	VoicePresetBrodie   VoicePreset = "Brodie"
	VoicePresetSandra   VoicePreset = "Sandra"
	VoicePresetKirk     VoicePreset = "Kirk"
	VoicePresetKylie    VoicePreset = "Kylie"
	VoicePresetLara     VoicePreset = "Lara"
	VoicePresetLisa     VoicePreset = "Lisa"
	VoicePresetMalachi  VoicePreset = "Malachi"
	VoicePresetMarlene  VoicePreset = "Marlene"
	VoicePresetMartin   VoicePreset = "Martin"
	VoicePresetMiriam   VoicePreset = "Miriam"
	VoicePresetMonster  VoicePreset = "Monster"
	VoicePresetPaula    VoicePreset = "Paula"
	VoicePresetPip      VoicePreset = "Pip"
	VoicePresetRusty    VoicePreset = "Rusty"
	VoicePresetRagnar   VoicePreset = "Ragnar"
	VoicePresetXylar    VoicePreset = "Xylar"
	VoicePresetMaggie   VoicePreset = "Maggie"
	VoicePresetJack     VoicePreset = "Jack"
	VoicePresetKatie    VoicePreset = "Katie"
	VoicePresetNoah     VoicePreset = "Noah"
	VoicePresetJames    VoicePreset = "James"
	VoicePresetRina     VoicePreset = "Rina"
	VoicePresetElla     VoicePreset = "Ella"
	VoicePresetMariah   VoicePreset = "Mariah"
	VoicePresetFrank    VoicePreset = "Frank"
	VoicePresetClaudia  VoicePreset = "Claudia"
	VoicePresetNiki     VoicePreset = "Niki"
	VoicePresetVincent  VoicePreset = "Vincent"
	VoicePresetKendrick VoicePreset = "Kendrick"
	VoicePresetMyrna    VoicePreset = "Myrna"
	VoicePresetTom      VoicePreset = "Tom"
	VoicePresetWanda    VoicePreset = "Wanda"
	VoicePresetBenjamin VoicePreset = "Benjamin"
	VoicePresetKiana    VoicePreset = "Kiana"
	VoicePresetRachel   VoicePreset = "Rachel"
)
