package load

import (
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestReadFrozenImageList(t *testing.T) {
	const ref = "busybox:latest@sha256:95cf004f559831017cdf4628aaf1bb30133677be8702a8c5f2994629f637a209"

	for _, command := range []string{
		"./contrib/download-frozen-image-v2.sh",
		"/download-frozen-image-v2.sh",
	} {
		t.Run(command, func(t *testing.T) {
			dockerfile := filepath.Join(t.TempDir(), "Dockerfile")
			content := "RUN " + command + " /build \\\n" +
				"    " + ref + "\n"

			assert.NilError(t, os.WriteFile(
				dockerfile, []byte(content), 0600,
			))

			refs, err := readFrozenImageList(
				t.Context(), dockerfile,
				[]string{"busybox:latest"},
			)
			assert.NilError(t, err)

			assert.Check(t, is.DeepEqual(
				refs,
				map[string]string{"busybox:latest": ref},
			))
		})
	}
}
