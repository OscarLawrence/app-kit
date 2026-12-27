package release

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// OfferOptions describes the source offer of one release.
type OfferOptions struct {
	Sources, Output, App, Version, Contact string
}

var archiveName = regexp.MustCompile(`\.(tar\.(gz|xz|bz2|zst)|zip)$`)

func copyHashed(source, destination string) (string, error) {
	in, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, digest), in)
	if closing := out.Close(); err == nil {
		err = closing
	}
	return hex.EncodeToString(digest.Sum(nil)), err
}

const retention = `# Keeping the source offer available

Publish this directory unchanged at an address you control and record that
address in qt_source_url (licensing/licensing.json).

- Keep it online for as long as you offer the application, and afterwards for
  as long as the license requires. If you ship the source beside the download,
  keep both together. A written offer must stay valid for at least three years.
- Keep one directory per release. Never replace the archives of an old release.
- Add the source of every change you make to Qt, and say what you changed.
- A link to the Qt Project's downloads is not enough according to Qt's FAQ.
- Check the address and SHA256SUMS again before each release.

This is general guidance, not legal advice.
`

// SourceOffer writes a page that offers the given Qt source archives. The
// output directory must be new.
func SourceOffer(o OfferOptions) error {
	entries, err := os.ReadDir(o.Sources)
	if err != nil {
		return err
	}
	var archives []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && archiveName.MatchString(entry.Name()) {
			archives = append(archives, entry.Name())
		}
	}
	if len(archives) == 0 {
		return errors.New("no source archives (.tar.* or .zip) in " + o.Sources)
	}
	if err := os.MkdirAll(filepath.Dir(o.Output), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(o.Output, 0o755); err != nil {
		return err
	}
	var sums, items strings.Builder
	for _, name := range archives {
		digest, err := copyHashed(filepath.Join(o.Sources, name), filepath.Join(o.Output, name))
		if err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%s  %s\n", digest, name)
		fmt.Fprintf(&items, "<li><a href=\"%s\">%s</a><br><code>SHA-256 %s</code></li>\n",
			url.PathEscape(name), html.EscapeString(name), digest)
	}
	title := html.EscapeString(o.App + " " + o.Version + ": Qt source code")
	page := fmt.Sprintf(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title></head>
<body>
<h1>%s</h1>
<p>%s %s uses the Qt framework under the GNU Lesser General Public License
version 3. These are the sources of the Qt that it is distributed with.</p>
<ul>
%s</ul>
<p>Questions and requests for the source: %s</p>
</body>
</html>
`, title, title, html.EscapeString(o.App), html.EscapeString(o.Version), items.String(), html.EscapeString(o.Contact))
	for name, text := range map[string]string{"index.html": page, "SHA256SUMS": sums.String(), "RETENTION.md": retention} {
		if err := os.WriteFile(filepath.Join(o.Output, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}
