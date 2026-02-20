package codexsdk

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var tomlBareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// serializeConfigOverrides flattens a CodexConfigObject into a list of
// "key=value" strings compatible with the Codex CLI --config flag.
//
// The implementation follows TypeScript SDK semantics where representable in
// Go while also accepting common Go map/slice forms.
func serializeConfigOverrides(config CodexConfigObject) ([]string, error) {
	var overrides []string
	if err := flattenConfig(config, "", &overrides); err != nil {
		return nil, err
	}
	return overrides, nil
}

// flattenConfig recursively flattens a config value into dotted-path TOML
// assignments.
func flattenConfig(value interface{}, prefix string, overrides *[]string) error {
	obj, ok := asObjectMap(value)
	if !ok {
		if prefix != "" {
			v, err := toTomlValue(value, prefix)
			if err != nil {
				return err
			}
			*overrides = append(*overrides, prefix+"="+v)
			return nil
		}
		return fmt.Errorf("Codex config overrides must be a plain object")
	}

	if prefix == "" && len(obj) == 0 {
		return nil
	}

	if prefix != "" && len(obj) == 0 {
		*overrides = append(*overrides, prefix+"={}")
		return nil
	}

	// Sort keys for deterministic output
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if key == "" {
			return fmt.Errorf("Codex config override keys must be non-empty strings")
		}
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		child := obj[key]
		if child == nil {
			return fmt.Errorf("Codex config override at %s cannot be null", path)
		}
		if isPlainObject(child) {
			if err := flattenConfig(child, path, overrides); err != nil {
				return err
			}
		} else {
			v, err := toTomlValue(child, path)
			if err != nil {
				return err
			}
			*overrides = append(*overrides, path+"="+v)
		}
	}
	return nil
}

// toTomlValue converts a single value to a TOML literal string.
func toTomlValue(value interface{}, path string) (string, error) {
	if value == nil {
		return "", fmt.Errorf("Codex config override at %s cannot be null", path)
	}

	switch v := value.(type) {
	case string:
		return strconv.Quote(v), nil
	case bool:
		if v {
			return "true", nil
		}
		return "false", nil
	}

	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		f := rv.Convert(reflect.TypeOf(float64(0))).Float()
		if math.IsInf(f, 0) || math.IsNaN(f) {
			return "", fmt.Errorf("Codex config override at %s must be a finite number", path)
		}
		// JavaScript number stringification prefers concise decimal/scientific forms.
		return formatJSNumber(f), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10), nil
	case reflect.Slice, reflect.Array:
		parts := make([]string, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			elemPath := fmt.Sprintf("%s[%d]", path, i)
			rendered, err := toTomlValue(rv.Index(i).Interface(), elemPath)
			if err != nil {
				return "", err
			}
			parts[i] = rendered
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case reflect.Map:
		obj, ok := asObjectMap(value)
		if !ok {
			return "", fmt.Errorf("Unsupported Codex config override value at %s: %T", path, value)
		}

		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		var parts []string
		for _, k := range keys {
			if k == "" {
				return "", fmt.Errorf("Codex config override keys must be non-empty strings")
			}
			child := obj[k]
			if child == nil {
				return "", fmt.Errorf("Codex config override at %s.%s cannot be null", path, k)
			}
			childVal, err := toTomlValue(child, path+"."+k)
			if err != nil {
				return "", err
			}
			parts = append(parts, formatTomlKey(k)+" = "+childVal)
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	default:
		return "", fmt.Errorf("Unsupported Codex config override value at %s: %T", path, value)
	}
}

// formatTomlKey returns the key as a bare TOML key if possible, or quoted.
func formatTomlKey(key string) string {
	if tomlBareKey.MatchString(key) {
		return key
	}
	return strconv.Quote(key)
}

func formatJSNumber(f float64) string {
	formatted := strconv.FormatFloat(f, 'g', -1, 64)
	parts := strings.SplitN(formatted, "e", 2)
	if len(parts) != 2 {
		return formatted
	}

	mantissa := parts[0]
	exp := parts[1]
	sign := ""
	if strings.HasPrefix(exp, "+") || strings.HasPrefix(exp, "-") {
		sign = exp[:1]
		exp = exp[1:]
	}
	exp = strings.TrimLeft(exp, "0")
	if exp == "" {
		exp = "0"
	}
	return mantissa + "e" + sign + exp
}

// isPlainObject returns true if value is a map with string keys.
func isPlainObject(value interface{}) bool {
	_, ok := asObjectMap(value)
	return ok
}

// asObjectMap converts maps with string keys into map[string]interface{}.
func asObjectMap(value interface{}) (map[string]interface{}, bool) {
	if value == nil {
		return nil, false
	}
	if m, ok := value.(map[string]interface{}); ok {
		return m, true
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Map || rv.Type().Key().Kind() != reflect.String {
		return nil, false
	}

	obj := make(map[string]interface{}, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		obj[iter.Key().String()] = iter.Value().Interface()
	}
	return obj, true
}
