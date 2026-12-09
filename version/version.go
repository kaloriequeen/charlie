package version

import (
	"fmt"
)

const VERSION string = "v0.0.1"

func ReleaseArtifact(name string) string {
	return fmt.Sprintf("https://github.com/kaloriequeen/charlie/releases/download/%s/%s", VERSION, name)
}
