package snippet

import (
	"regexp"
	"strings"
)

var placeholder = regexp.MustCompile(`<([a-zA-Z_][a-zA-Z0-9_-]*)(?:=([^<>\r\n]*))?>`)

type Parameter struct {
	Name       string
	Default    string
	HasDefault bool
}

func Parameters(text string) []Parameter {
	var parameters []Parameter
	seen := make(map[string]bool)
	for _, match := range placeholder.FindAllStringSubmatchIndex(text, -1) {
		name := text[match[2]:match[3]]
		if seen[name] {
			continue
		}
		seen[name] = true
		parameter := Parameter{Name: name, HasDefault: match[4] >= 0}
		if parameter.HasDefault {
			parameter.Default = text[match[4]:match[5]]
		}
		parameters = append(parameters, parameter)
	}
	return parameters
}

func Render(text string, values map[string]string) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		name, _, _ := strings.Cut(match[1:len(match)-1], "=")
		return values[name]
	})
}
