// Command inkcosmos is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata" // the clocks of every place, which the tablet may not have

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos"
	"inkcosmos/internal/application"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/ui/app"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

const (
	appName   = "inkcosmos"
	stateFile = "state.json"
	// stateFormat versions the state file.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, inkcosmos.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkcosmos.Manifest, Logo: inkcosmos.Logo, Subtitle: application.Subtitle, Version: inkcosmos.Version,
		Licence: inkcosmos.Licence, Address: inkcosmos.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	data, err := packed.Load()
	if err != nil {
		log.Printf("what is built in: %v", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	pictures := paint.Pictures{Read: packed.Picture, Log: log}
	app.New(app.Deps{
		Desk: application.Open(data.Sources(), application.Ports{
			Store: statefile.New[application.State](filepath.Join(session.Config, stateFile), stateFormat), Log: log, Now: time.Now, Zone: time.LoadLocation,
		}),
		Stock: shelf.Open(session.Cache, inkcosmos.Agent(), log),
		Has:   paint.Has(fonts),
		Log:   log,
		Painters: app.Painters{
			Landscape: paint.New(layout.Landscape, fonts, info.About, pictures),
			Portrait:  paint.New(layout.Portrait, fonts, info.About, pictures),
		},
		Screen: session.Screen,
		After:  time.After,
		Awake:  awake.New(appName, log).Hold,
		Info:   info,
	}).Run(ctx)
	return 0
}
