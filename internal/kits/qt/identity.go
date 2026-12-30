package qt

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OscarLawrence/app-kit/internal/project"
)

// Options is what a developer chooses for a new project. Empty DisplayName,
// AppID, QMLURI and CopyrightHolder select the documented defaults.
type Options struct {
	Slug, DisplayName, AppID, QMLURI string
	License, CopyrightHolder         string
	QtLicense                        string
	Platforms                        string
}

// Platforms lists the targets. Desktop is always generated: it is where the
// tests run. Mobile targets add to it.
var Platforms = []string{"desktop", "android", "ios"}

var licenses = map[string][2]string{
	"proprietary": {"LicenseRef-Proprietary", "LICENSE.proprietary.in"},
	"mit":         {"MIT", "LICENSE.mit.in"},
}

var qtLicenses = map[string]string{
	"lgpl":       "LGPL-3.0-only",
	"commercial": "LicenseRef-Qt-Commercial",
}

var (
	segmentPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)
)

// Android package names are Java packages.
var javaKeywords = strings.Fields(`abstract assert boolean break byte case catch char class const
	continue default do double else enum extends false final finally float for goto if
	implements import instanceof int interface long native new null package private
	protected public return short static strictfp super switch synchronized this throw
	throws transient true try void volatile while`)

// SelectPlatforms parses a comma-separated platform list into canonical order.
func SelectPlatforms(value string) ([]string, error) {
	invalid := fmt.Errorf("platforms must be a comma-separated list from: %s", strings.Join(Platforms, ", "))
	seen := map[string]bool{}
	for _, name := range strings.Split(value, ",") {
		if seen[name] || !slices.Contains(Platforms, name) {
			return nil, invalid
		}
		seen[name] = true
	}
	if !seen["desktop"] {
		return nil, errors.New("platforms must include desktop, where the project's tests run")
	}
	var selected []string
	for _, name := range Platforms {
		if seen[name] {
			selected = append(selected, name)
		}
	}
	return selected, nil
}

var (
	xmlText  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	xmlAttr  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;")
	android  = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "'", `\'`, "@", `\@`, "?", `\?`)
	cString  = strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	plistVar = strings.NewReplacer("@", "&#64;", "$", "&#36;")
)

// values validates the options and returns the template substitutions.
func values(o Options, platforms []string) (map[string]string, error) {
	if err := project.CheckSlug(o.Slug); err != nil {
		return nil, err
	}
	stem := strings.ReplaceAll(o.Slug, "-", "_")
	appID, uri := o.AppID, o.QMLURI
	if appID == "" {
		appID = "dev.nativeappkit." + stem
	}
	if uri == "" {
		uri = "App." + stem
	}
	for _, check := range []struct {
		label, value string
		minimum      int
	}{{"app ID", appID, 3}, {"QML URI", uri, 2}} {
		parts := strings.Split(check.value, ".")
		valid := len(check.value) <= 128 && len(parts) >= check.minimum
		for _, part := range parts {
			valid = valid && segmentPattern.MatchString(part) && !project.WindowsReserved(part)
		}
		if !valid {
			return nil, fmt.Errorf("%s must have at least %s dot-separated identifiers (letters first; ASCII letters, digits and underscores; 128 characters max)",
				check.label, strconv.Itoa(check.minimum))
		}
	}
	first := strings.ToLower(strings.Split(uri, ".")[0])
	if strings.HasPrefix(first, "qt") || strings.HasPrefix(first, "nativeappkit") {
		return nil, errors.New("QML URI must use an application-owned namespace (for example MyOrg.MyApp)")
	}
	name, err := project.DisplayName(o.DisplayName, o.Slug)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(appID, ".")
	if slices.Contains(platforms, "android") &&
		slices.ContainsFunc(parts, func(part string) bool { return slices.Contains(javaKeywords, part) }) {
		return nil, errors.New("app ID segments must not be Java keywords when targeting Android")
	}
	holder := o.CopyrightHolder
	if holder == "" {
		holder = "[COPYRIGHT HOLDER]"
	}
	if !project.OneLine(holder) {
		return nil, errors.New("copyright holder must be 1–120 characters on one line without surrounding whitespace")
	}
	recorded := o.CopyrightHolder
	encoded, err := json.Marshal(recorded)
	if err != nil {
		return nil, err
	}
	domain := slices.Clone(parts[:len(parts)-1])
	slices.Reverse(domain)
	mobileBlock := ""
	archLicenses := "'MIT'"
	if id := licenses[o.License][0]; id != "MIT" {
		archLicenses = "'" + id + "' " + archLicenses
	}
	if len(platforms) > 1 {
		mobileBlock = "if(ANDROID OR IOS)\n    include(platforms/mobile.cmake)\n    return()\nendif()\n\n"
	}
	return map[string]string{
		"COPYRIGHT_HOLDER": holder,
		"HOLDER_JSON":      string(encoded),
		"QT_LICENSE_ID":    qtLicenses[o.QtLicense],
		"YEAR":             strconv.Itoa(time.Now().Year()),
		"LICENSE_ID":       licenses[o.License][0],
		"ARCH_LICENSES":    archLicenses,
		"SLUG":             o.Slug,
		"APP_ID":           appID,
		"DOMAIN":           strings.Join(domain, "."),
		"QML_URI":          uri,
		"QML_PATH":         strings.ReplaceAll(uri, ".", "/"),
		"STRING_NAME":      `"` + cString.Replace(name) + `"`,
		"DESKTOP_NAME":     strings.ReplaceAll(name, `\`, `\\`),
		"BUNDLE_ID":        strings.ReplaceAll(appID, "_", "-"),
		"PLIST_NAME":       plistVar.Replace(xmlAttr.Replace(name)),
		"ANDROID_NAME":     xmlText.Replace(android.Replace(name)),
		"MOBILE_BLOCK":     mobileBlock,
	}, nil
}
