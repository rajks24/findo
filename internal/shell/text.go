package shell

import "strings"

var lineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// NormalizeLineEndings prepares stored command text for a shell. Existing
// entries can contain carriage returns from pasted multiline input.
func NormalizeLineEndings(text string) string {
	return lineEndings.Replace(text)
}
