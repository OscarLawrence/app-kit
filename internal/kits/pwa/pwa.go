// Package pwa is App Kit for web apps behind the shared CLI: installable,
// local-first web apps in TypeScript.
package pwa

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
)

//go:embed README.md.in
var readme string

// Kit describes the web app kit.
var Kit = kit.Kit{
	Name:    "pwa",
	Summary: "installable, offline web apps in TypeScript and Preact",
	Sources: []string{".gitignore", "AGENTS.md", "LICENSE", "biome.json", "e2e", "icons", "index.html",
		"package-lock.json", "package.json", "playwright.config.ts", "public", "scripts", "src", "test",
		"tsconfig.json", "tsconfig.worker.json", "vite.config.ts"},
	Owned: []string{"src/kit", "vite.config.ts", "scripts", "e2e/build.ts", "e2e/fixtures.ts", "biome.json",
		"playwright.config.ts", "tsconfig.json", "tsconfig.worker.json"},
	New: func(flags *flag.FlagSet) func(fs.FS, kit.App, *kit.Prompt) (kit.Fill, error) {
		name := flags.String("display-name", "", "name shown to users (default: made from the slug)")
		return func(files fs.FS, app kit.App, _ *kit.Prompt) (kit.Fill, error) { return prepare(files, app, *name) }
	},
	Doctor: func(*flag.FlagSet) func(*host.Report, host.Environment) error {
		return doctor
	},
}

type edit struct {
	old, new string
	count    int
}

// prepare copies the kit, which is itself a working app, and gives it a new
// identity. An edit that no longer fits the kit is an error, not a silent skip.
func prepare(files fs.FS, app kit.App, displayName string) (kit.Fill, error) {
	slug := app.Slug
	if err := project.CheckSlug(slug); err != nil {
		return nil, err
	}
	name, err := project.DisplayName(displayName, slug)
	if err != nil {
		return nil, err
	}
	licenseText, err := app.LicenseText()
	if err != nil {
		return nil, err
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(name); err != nil {
		return nil, err
	}
	quoted := strings.TrimSpace(encoded.String())
	own, renamed := `"name": "pwa-app-kit"`, `"name": "`+slug+`"`
	license := edit{`"license": "MIT"`, `"license": "UNLICENSED"`, 1}
	if app.License == kit.MIT {
		license.new = license.old
	}
	edits := map[string][]edit{
		"package.json": {{own, renamed, 1}, license,
			{`"description": "Starter for installable, local-first web apps"`, `"description": ` + quoted, 1}},
		"src/app/data.ts": {{`APP_ID = "pwa-app-kit"`, `APP_ID = "` + slug + `"`, 1}},
		"index.html":      {{"<title>App Kit</title>", "<title>" + html.EscapeString(name) + "</title>", 1}},
		"public/manifest.webmanifest": {{`"name": "App Kit"`, `"name": ` + quoted, 1},
			{`"short_name": "App Kit"`, `"short_name": ` + quoted, 1}},
	}
	output := map[string][]byte{}
	err = fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		for _, e := range edits[path] {
			if found := bytes.Count(data, []byte(e.old)); found != e.count {
				return fmt.Errorf("%s: expected %q %d time(s), found %d", path, e.old, e.count, found)
			}
			data = bytes.ReplaceAll(data, []byte(e.old), []byte(e.new))
		}
		delete(edits, path)
		if path == "LICENSE" {
			path = kit.KitLicense
		}
		output[path] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(edits) != 0 {
		return nil, fmt.Errorf("the kit snapshot lacks files that carry the app's identity: %v", edits)
	}
	// Other packages in the lockfile have licenses too, so only its start is edited.
	lock := string(output["package-lock.json"])
	head, rest, found := strings.Cut(lock, `"dependencies"`)
	if !found || strings.Count(head, own) != 2 || strings.Count(head, license.old) != 1 {
		return nil, fmt.Errorf("package-lock.json does not start with the kit's own entry")
	}
	head = strings.ReplaceAll(strings.ReplaceAll(head, own, renamed), license.old, license.new)
	output["package-lock.json"] = []byte(head + `"dependencies"` + rest)
	output["LICENSE"] = []byte(licenseText)
	output["README.md"] = []byte(strings.ReplaceAll(readme, "@NAME@", name))
	return func(tree string) error {
		for path, data := range output {
			if err := project.Write(filepath.Join(tree, filepath.FromSlash(path)), data, 0o666); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

func doctor(r *host.Report, env host.Environment) error {
	r.Section("web")
	fix := "Install Node.js 24 or newer from https://nodejs.org or your package manager."
	r.Version(env, "Node.js 24+", "node", fix, 24)
	r.Tool(env, true, "npm", fix, "npm")
	r.Tool(env, false, "adb (testing on an Android phone)", "Install the Android platform tools.", "adb")
	r.Line(false, false, "Chromium for the browser tests", "not checked",
		"In the app, run once: npx playwright install --no-shell chromium")
	return nil
}
