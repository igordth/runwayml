package runwayml

type Model string
type VideoModel Model
type ImageModel Model
type AudioModel Model

const (
	ModelGen3aTurbo             VideoModel = "gen3a_turbo"
	ModelGen4_5                 VideoModel = "gen4.5"                     // most advanced video generation
	ModelGen4Turbo              VideoModel = "gen4_turbo"                 // efficient video generation
	ModelGen4Aleph              VideoModel = "gen4_aleph"                 // video editing/stylization
	ModelActTwo                 VideoModel = "act_two"                    // character animation/video
	ModelVeo3                   VideoModel = "veo3"                       // text or image to video
	ModelVeo3_1                 VideoModel = "veo3.1"                     // next-gen video generation
	ModelVeo3_1Fast             VideoModel = "veo3.1_fast"                // faster video generation
	ModelGen4Image              ImageModel = "gen4_image"                 // advanced image generation
	ModelGen4ImageTurbo         ImageModel = "gen4_image_turbo"           // budget image generation
	ModelGemini2_5Flash         ImageModel = "gemini_2.5_flash"           // text/image to image
	ModelElevenMultilingualV2   AudioModel = "eleven_multilingual_v2"     // multilingual audio
	ModelElevenTextToSoundV2    AudioModel = "eleven_text_to_sound_v2"    // text to sound
	ModelElevenVoiceIsolation   AudioModel = "eleven_voice_isolation"     // isolate voice
	ModelElevenVoiceDubbing     AudioModel = "eleven_voice_dubbing"       // voice dubbing
	ModelElevenMultilingualSTS2 AudioModel = "eleven_multilingual_sts_v2" // speech‑to‑speech
)
