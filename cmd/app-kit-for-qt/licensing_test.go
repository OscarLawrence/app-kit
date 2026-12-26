package main

import (
	"io"
	"strings"
	"testing"

	"github.com/OscarLawrence/app-kit-for-qt/internal/scaffold"
)

func TestAskLicensing(t *testing.T) {
	o := scaffold.Options{License: "proprietary", QtLicense: "lgpl"}
	err := askLicensing(strings.NewReader("Example Org\n\ncommercial\n"), io.Discard, &o, nil)
	if err != nil || o.CopyrightHolder != "Example Org" || o.License != "proprietary" || o.QtLicense != "commercial" {
		t.Errorf("%+v, %v", o, err)
	}
	// A choice made with a flag is not asked again.
	o = scaffold.Options{License: "mit"}
	err = askLicensing(strings.NewReader("\n\n"), io.Discard, &o, map[string]bool{"license": true})
	if err != nil || o.License != "mit" {
		t.Errorf("%+v, %v", o, err)
	}
	if err := askLicensing(strings.NewReader(""), io.Discard, &o, nil); err == nil {
		t.Error("closed input was accepted")
	}
}
