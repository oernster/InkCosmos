package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"inkcosmos"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/internal/ui/shot"
	"inkcosmos/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its mock-up before it was kept (FR-001, FR-002, FR-020 to FR-029, FR-040 to
// FR-047, FR-060 to FR-067, FR-110 to FR-113, NFR-COLOUR-002). A plain stand-in
// takes the photographs' places, so that the images stay small.
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkcosmos.Manifest, inkcosmos.Logo)
	if err != nil {
		t.Fatal(err)
	}
	data, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	shots, err := shot.Draw(data.Sources(), about, paint.Pictures{Read: testkit.Picture, Log: &commonkit.Log{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}
