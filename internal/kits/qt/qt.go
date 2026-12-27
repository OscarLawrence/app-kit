// Package qt is App Kit for Qt behind the shared CLI: C++20 and Qt Quick apps
// for desktop, Android and iOS.
package qt

import (
	"flag"
	"io/fs"

	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
)

const platformsHelp = "comma-separated targets: desktop (required), android, ios"

// Kit describes the Qt kit.
var Kit = kit.Kit{
	Name:    "qt",
	Summary: "native desktop and mobile apps in C++ and Qt Quick",
	Sources: []string{"LICENSE", templates, workflow, SnapshotArchive, SnapshotManifest},
	Owned:   []string{"third_party/native-app-kit", "packaging", "platforms", ".github/workflows"},
	New: func(flags *flag.FlagSet) func(fs.FS, kit.App, *kit.Prompt) (kit.Fill, error) {
		var o Options
		flags.StringVar(&o.DisplayName, "display-name", "", "name shown to users (default: made from the slug)")
		flags.StringVar(&o.AppID, "app-id", "", "reverse-DNS identifier (default: dev.nativeappkit.<slug with underscores>)")
		flags.StringVar(&o.QMLURI, "qml-uri", "", "application QML namespace (default: App.<slug with underscores>)")
		flags.StringVar(&o.QtLicense, "qt-license", "lgpl", "Qt license you use: lgpl or commercial")
		flags.StringVar(&o.Platforms, "platforms", "desktop", platformsHelp)
		return func(files fs.FS, app kit.App, prompt *kit.Prompt) (kit.Fill, error) {
			o.Slug, o.License, o.CopyrightHolder = app.Slug, app.License, app.Holder
			if err := prompt.Ask("qt-license", "Qt license you use: lgpl (free, with duties) or commercial (bought)", "lgpl",
				&o.QtLicense); err != nil {
				return nil, err
			}
			return prepare(files, o)
		}
	},
	Doctor: func(flags *flag.FlagSet) func(*host.Report, host.Environment) error {
		platforms := flags.String("platforms", "desktop", platformsHelp)
		return func(report *host.Report, env host.Environment) error {
			selected, err := SelectPlatforms(*platforms)
			if err != nil {
				return err
			}
			runDoctor(report, env, selected)
			return nil
		}
	},
	Commands: []kit.Command{
		{Name: "license", Summary: "explain a project's licensing state and what a release needs", Run: runLicense},
		{Name: "qt-notices", Summary: "collect Qt's third-party notices for a staged package", Run: runQtNotices},
		{Name: "source-offer", Summary: "make the page that offers your Qt source", Run: runSourceOffer},
		{Name: "relink-kit", Summary: "collect what users need to relink with their own Qt", Run: runRelinkKit},
	},
}
