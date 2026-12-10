package formish_test

import (
	"os"
	"path/filepath"
	"testing"

	formish "github.com/frinknet/goldmark-formish"
)

func TestGoldenFixtures(t *testing.T) {
	entries, err := os.ReadDir("testdata/input")
	if err != nil {
		t.Fatalf("failed to read testdata/input: %v", err)
	}

	for _, e := range entries {
		name := e.Name()
		ext := filepath.Ext(name)
		if ext != ".formish" {
			continue
		}
		base := name[:len(name)-len(ext)]

		t.Run(base, func(t *testing.T) {
			inputData, err := os.ReadFile(filepath.Join("testdata/input", name))
			if err != nil {
				t.Fatalf("failed to read input %s: %v", name, err)
			}

			out, err := formish.Render(inputData)
			if err != nil {
				t.Fatalf("failed to render %s: %v", name, err)
			}

			goldenData, err := os.ReadFile(filepath.Join("testdata/golden", base+".html"))
			if err != nil {
				t.Fatalf("failed to read golden %s.html: %v", base, err)
			}

			if string(out) != string(goldenData) {
				t.Errorf("output for %s does not match golden\nGot:\n%s\nWant:\n%s", name, string(out), string(goldenData))
			}
		})
	}
}
