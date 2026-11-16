package canonical

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

var ErrUnsupportedValue = errors.New("canonical json accepts only objects, arrays, strings, and integers")

const hexDigits = "0123456789abcdef"

func Marshal(value any) ([]byte, error) {
	var builder strings.Builder
	if err := write(&builder, value); err != nil {
		return nil, err
	}
	return []byte(builder.String()), nil
}

func Hash(value any) ([]byte, []byte, error) {
	encoded, err := Marshal(value)
	if err != nil {
		return nil, nil, err
	}
	sum := sha256.Sum256(encoded)
	return encoded, sum[:], nil
}

func write(builder *strings.Builder, value any) error {
	switch typed := value.(type) {
	case map[string]any:
		return writeObject(builder, typed)
	case []any:
		return writeArray(builder, typed)
	case []string:
		return writeArray(builder, toAny(typed))
	case string:
		writeString(builder, typed)
	case int:
		builder.WriteString(strconv.Itoa(typed))
	case int64:
		builder.WriteString(strconv.FormatInt(typed, 10))
	default:
		return fmt.Errorf("%w: %T", ErrUnsupportedValue, value)
	}
	return nil
}

func writeObject(builder *strings.Builder, object map[string]any) error {
	keys := make([]string, 0, len(object))
	normalized := make(map[string]any, len(object))
	for key, value := range object {
		nfc := norm.NFC.String(key)
		keys = append(keys, nfc)
		normalized[nfc] = value
	}
	slices.Sort(keys)
	builder.WriteByte('{')
	for index, key := range keys {
		if index > 0 {
			builder.WriteByte(',')
		}
		writeString(builder, key)
		builder.WriteByte(':')
		if err := write(builder, normalized[key]); err != nil {
			return err
		}
	}
	builder.WriteByte('}')
	return nil
}

func writeArray(builder *strings.Builder, items []any) error {
	builder.WriteByte('[')
	for index, item := range items {
		if index > 0 {
			builder.WriteByte(',')
		}
		if err := write(builder, item); err != nil {
			return err
		}
	}
	builder.WriteByte(']')
	return nil
}

func toAny(items []string) []any {
	converted := make([]any, 0, len(items))
	for _, item := range items {
		converted = append(converted, item)
	}
	return converted
}

func writeString(builder *strings.Builder, text string) {
	builder.WriteByte('"')
	for _, r := range norm.NFC.String(text) {
		writeRune(builder, r)
	}
	builder.WriteByte('"')
}

var shortEscapes = map[rune]string{'"': `\"`, '\\': `\\`, '\b': `\b`, '\f': `\f`, '\n': `\n`, '\r': `\r`, '\t': `\t`}

func writeRune(builder *strings.Builder, r rune) {
	if escape, found := shortEscapes[r]; found {
		builder.WriteString(escape)
		return
	}
	if r < 0x20 {
		builder.WriteString(`\u00`)
		builder.WriteByte(hexDigits[r>>4])
		builder.WriteByte(hexDigits[r&0xF])
		return
	}
	builder.WriteRune(r)
}
