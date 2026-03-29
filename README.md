# Runway

Golang library for working with the [Runway](https://runwayml.com/) [API](https://docs.dev.runwayml.com/api/).

# Generating methods

* [Image to video](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1image_to_video/post)
* [Text to video](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1text_to_video/post)
* [Video to video](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1video_to_video/post)
* [Text/Image to Image](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1text_to_image/post)
* [Control a character](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1character_performance/post)
* [Generate sound effects](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1sound_effect/post)
* [Speech to speech](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1speech_to_speech/post)
* [Text to speech](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1text_to_speech/post)
* [Voice dubbing](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1voice_dubbing/post)
* [Voice isolation](https://docs.dev.runwayml.com/api/#tag/Start-generating/paths/~1v1~1voice_isolation/post)

See the `GenerationMethods` interface.

# Task methods

* [Get task detail](https://docs.dev.runwayml.com/api/#tag/Task-management/paths/~1v1~1tasks~1%7Bid%7D/get)
* [Cancel or delete a task](https://docs.dev.runwayml.com/api/#tag/Task-management/paths/~1v1~1tasks~1%7Bid%7D/delete)

See the `TaskMethods` interface.

# Example usage

```go
package main

import (
	"context"
	"fmt"

	"github.com/igordth/runwayml"
)

func main() {
	api := runwayml.NewDefault() // init default client

	taskID, err := api.ImageToVideo(context.Background(), "MY_API_KEY", runwayml.ImageToVideoRequest{
		Model:       runwayml.ModelGen4_5,
		PromptImage: "https://upload.wikimedia.org/wikipedia/commons/b/b6/Felis_catus-cat_on_snow.jpg",
		PromptText:  "Let the cat go",
		Duration:    2,
		Ratio:       runwayml.Ratio960x960,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("ImageToVideo task created: ", taskID)
}
```

# Sources

* API https://docs.dev.runwayml.com/api/
* Docs https://docs.dev.runwayml.com/
* Playground  https://dev.runwayml.com/models