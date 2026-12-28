// Package kits lists the app kits that the CLI knows.
package kits

import (
	"strings"

	"github.com/OscarLawrence/app-kit/internal/kits/blood"
	"github.com/OscarLawrence/app-kit/internal/kits/gpui"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/kits/pwa"
	"github.com/OscarLawrence/app-kit/internal/kits/qt"
)

// All holds every kit in the order shown to users.
var All = []kit.Kit{pwa.Kit, qt.Kit, gpui.Kit, blood.Kit}

// Find returns the kit with this name.
func Find(name string) (kit.Kit, error) {
	var names []string
	for _, k := range All {
		if k.Name == name {
			return k, nil
		}
		names = append(names, k.Name)
	}
	return kit.Kit{}, kit.Usagef("unknown kit %q, expected one of: %s", name, strings.Join(names, ", "))
}
