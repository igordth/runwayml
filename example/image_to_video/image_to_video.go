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
