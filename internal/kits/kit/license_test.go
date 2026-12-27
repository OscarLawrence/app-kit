package kit

import (
	"flag"
	"io"
	"strings"
	"testing"
)

func ask(t *testing.T, input io.Reader, args ...string) (App, error) {
	t.Helper()
	var app App
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	app.Flags(flags)
	if err := flags.Parse(args); err != nil {
		t.Fatal(err)
	}
	err := app.Ask(NewPrompt(input, io.Discard, flags))
	return app, err
}

func TestLicenseQuestions(t *testing.T) {
	for _, test := range []struct {
		input io.Reader
		args  []string
		want  App
	}{
		{strings.NewReader("mit\nExample Org\n"), nil, App{License: MIT, Holder: "Example Org"}},
		{strings.NewReader("\n\n"), nil, App{License: Proprietary}},
		// A choice made with a flag is not asked again.
		{strings.NewReader("Example Org\n"), []string{"--license=mit"}, App{License: MIT, Holder: "Example Org"}},
		{nil, nil, App{License: Proprietary}},
	} {
		if got, err := ask(t, test.input, test.args...); err != nil || got != test.want {
			t.Errorf("%+v, %v, wanted %+v", got, err, test.want)
		}
	}
	for _, input := range []string{"", "gpl\nOrg\n"} {
		if _, err := ask(t, strings.NewReader(input)); err == nil {
			t.Errorf("%q was accepted", input)
		}
	}
	if _, err := ask(t, nil, "--license=gpl"); err == nil {
		t.Error("an unknown license was accepted")
	}
}

func TestLicenseText(t *testing.T) {
	for _, test := range []struct {
		app  App
		want string
	}{
		{App{License: MIT, Holder: "Example Org"}, "Example Org\n\nPermission is hereby granted"},
		{App{License: Proprietary}, "[COPYRIGHT HOLDER]. All rights reserved."},
	} {
		if text, err := test.app.LicenseText(); err != nil || !strings.Contains(text, test.want) || strings.Contains(text, "@") {
			t.Errorf("%v\n%s", err, text)
		}
	}
	if _, err := (App{License: MIT, Holder: "a\nb"}).LicenseText(); err == nil {
		t.Error("a holder with a line break was accepted")
	}
}
