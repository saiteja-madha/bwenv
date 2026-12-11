// Package dotenv parses and renders bwsenv's literal dotenv format.
package dotenv

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"bwsenv/internal/environment"
)

const maxFile = 16 << 20

// Parse reads literal assignments without interpolation or shell execution.
func Parse(r io.Reader) (map[string]string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxFile+1))
	defer clear(data)
	if err != nil || len(data) > maxFile {
		return nil, errors.New("cannot read dotenv input or file is too large")
	}
	if !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
		return nil, errors.New("dotenv input must be UTF-8 without null bytes")
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	values := make(map[string]string)
	for i := 0; i < len(lines); i++ {
		line := strings.TrimLeftFunc(lines[i], unicode.IsSpace)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		number := i + 1
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || environment.ValidateKey(key) != nil {
			return nil, fmt.Errorf("invalid dotenv assignment on line %d", number)
		}
		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("duplicate dotenv key on line %d", number)
		}
		value = strings.TrimLeft(value, " \t")
		if strings.HasPrefix(value, "'") || strings.HasPrefix(value, "\"") {
			var quoted bool
			value, i, quoted = readQuoted(lines, i, value)
			if !quoted {
				return nil, fmt.Errorf("invalid quoted dotenv value on line %d", number)
			}
		} else {
			value = strings.TrimRightFunc(value, unicode.IsSpace)
			for j := 0; j < len(value); j++ {
				if value[j] == '#' && (j == 0 || value[j-1] == ' ' || value[j-1] == '\t') {
					value = value[:j]
					break
				}
			}
			value = strings.TrimRight(value, " \t")
		}
		values[key] = value
	}
	return values, nil
}

func readQuoted(lines []string, i int, first string) (string, int, bool) {
	quote := first[0]
	text := first[1:]
	var out strings.Builder
	for {
		for j := 0; j < len(text); j++ {
			ch := text[j]
			if ch == quote {
				tail := strings.TrimSpace(text[j+1:])
				return out.String(), i, tail == "" || strings.HasPrefix(tail, "#")
			}
			if quote == '"' && ch == '\\' {
				j++
				if j >= len(text) {
					return "", i, false
				}
				switch text[j] {
				case 'n':
					ch = '\n'
				case 'r':
					ch = '\r'
				case 't':
					ch = '\t'
				case '\\', '"', '$':
					ch = text[j]
				default:
					return "", i, false
				}
			}
			out.WriteByte(ch)
		}
		i++
		if i >= len(lines) {
			return "", i, false
		}
		out.WriteByte('\n')
		text = lines[i]
	}
}

// Render emits sorted, quoted assignments that Parse can read losslessly.
func Render(values map[string]string) ([]byte, error) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var out strings.Builder
	escape := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "$", "\\$", "\n", "\\n", "\r", "\\r", "\t", "\\t")
	for _, key := range keys {
		value := values[key]
		if environment.ValidateKey(key) != nil || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			return nil, errors.New("cannot render invalid dotenv key or value")
		}
		fmt.Fprintf(&out, "%s=\"%s\"\n", key, escape.Replace(value))
		if out.Len() > maxFile {
			return nil, errors.New("rendered dotenv file is too large")
		}
	}
	return []byte(out.String()), nil
}
