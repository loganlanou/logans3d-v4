package slug

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMake(t *testing.T) {
	tests := map[string]string{
		"Pachycephalosaurus":                  "pachycephalosaurus",
		"Bone Dragons (no wings)":             "bone-dragons-no-wings",
		"Deinosuchus (Prehistoric Crocodile)": "deinosuchus-prehistoric-crocodile",
		"Dinosaur Baby's in Egg":              "dinosaur-babys-in-egg",
		"Dinosaur Baby’s in Egg":              "dinosaur-babys-in-egg",
		"T-Rex - Articulated":                 "t-rex-articulated",
		"t-rex---articulated":                 "t-rex-articulated",
		"  Octopus (Large)  ":                 "octopus-large",
		"crystal-dragon-1a2b3c4d":             "crystal-dragon-1a2b3c4d",
		"":                                    "",
		"!!!":                                 "",
	}
	for in, want := range tests {
		assert.Equal(t, want, Make(in), "Make(%q)", in)
	}
}
