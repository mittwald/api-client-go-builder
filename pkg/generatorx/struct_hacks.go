package generatorx

import (
	"github.com/mitchellh/go-wordwrap"
	"github.com/moznion/gowrtr/generator"
	"strings"
)

func AddFieldComment(str *generator.Struct, comment string) *generator.Struct {
	wrapped := wordwrap.WrapString(strings.TrimSpace(comment), 80)
	lines := strings.Split(wrapped, "\n")

	for _, l := range lines {
		// gowrtr rejects struct fields with an empty type, so blank lines
		// (e.g. from trailing newlines or paragraph breaks in descriptions)
		// cannot be emitted and are skipped.
		if l = strings.TrimSpace(l); l == "" {
			continue
		}

		str = str.AddField("//", l)
	}

	return str
}
