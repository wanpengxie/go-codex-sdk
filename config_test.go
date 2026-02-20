package codexsdk

import (
	"math"
	"testing"
)

func TestSerializeConfigOverrides_EmptyObject(t *testing.T) {
	overrides, err := serializeConfigOverrides(CodexConfigObject{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 0 {
		t.Fatalf("expected 0 overrides, got %d: %v", len(overrides), overrides)
	}
}

func TestSerializeConfigOverrides_StringValue(t *testing.T) {
	config := CodexConfigObject{"key": "value"}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `key="value"`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_NumberValue(t *testing.T) {
	config := CodexConfigObject{"count": float64(42)}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := "count=42"
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_FloatValue(t *testing.T) {
	config := CodexConfigObject{"rate": float64(3.14)}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := "rate=3.14"
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_BooleanValues(t *testing.T) {
	config := CodexConfigObject{"enabled": true, "disabled": false}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 2 {
		t.Fatalf("expected 2 overrides, got %d", len(overrides))
	}
	// Keys are sorted
	if overrides[0] != "disabled=false" {
		t.Fatalf("expected %q, got %q", "disabled=false", overrides[0])
	}
	if overrides[1] != "enabled=true" {
		t.Fatalf("expected %q, got %q", "enabled=true", overrides[1])
	}
}

func TestSerializeConfigOverrides_ArrayValue(t *testing.T) {
	config := CodexConfigObject{
		"items": []interface{}{"a", "b", "c"},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `items=["a", "b", "c"]`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_NestedObject(t *testing.T) {
	config := CodexConfigObject{
		"parent": map[string]interface{}{
			"child": "value",
		},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `parent.child="value"`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_DeeplyNestedObject(t *testing.T) {
	config := CodexConfigObject{
		"a": map[string]interface{}{
			"b": map[string]interface{}{
				"c": "deep",
			},
		},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `a.b.c="deep"`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_EmptyNestedObject(t *testing.T) {
	config := CodexConfigObject{
		"empty": map[string]interface{}{},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := "empty={}"
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_NilValueReturnsError(t *testing.T) {
	config := CodexConfigObject{
		"present": "yes",
		"absent":  nil,
	}
	_, err := serializeConfigOverrides(config)
	if err == nil {
		t.Fatal("expected error for nil/null value")
	}
}

func TestSerializeConfigOverrides_TypedSlice(t *testing.T) {
	config := CodexConfigObject{
		"items": []string{"a", "b", "c"},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `items=["a", "b", "c"]`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_TypedMap(t *testing.T) {
	config := CodexConfigObject{
		"parent": map[string]string{
			"child": "value",
		},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `parent.child="value"`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestSerializeConfigOverrides_MixedTypes(t *testing.T) {
	config := CodexConfigObject{
		"str":  "hello",
		"num":  float64(10),
		"flag": true,
		"nested": map[string]interface{}{
			"inner": "val",
		},
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 4 {
		t.Fatalf("expected 4 overrides, got %d: %v", len(overrides), overrides)
	}
	// Sorted: flag, nested.inner, num, str
	expectations := []string{
		"flag=true",
		`nested.inner="val"`,
		"num=10",
		`str="hello"`,
	}
	for i, exp := range expectations {
		if overrides[i] != exp {
			t.Fatalf("override[%d]: expected %q, got %q", i, exp, overrides[i])
		}
	}
}

func TestSerializeConfigOverrides_StringWithSpecialChars(t *testing.T) {
	config := CodexConfigObject{
		"msg": "hello \"world\"\nnewline",
	}
	overrides, err := serializeConfigOverrides(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(overrides) != 1 {
		t.Fatalf("expected 1 override, got %d", len(overrides))
	}
	expected := `msg="hello \"world\"\nnewline"`
	if overrides[0] != expected {
		t.Fatalf("expected %q, got %q", expected, overrides[0])
	}
}

func TestToTomlValue_InlineTable(t *testing.T) {
	val := map[string]interface{}{
		"a": "x",
		"b": float64(1),
	}
	result, err := toTomlValue(val, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{a = "x", b = 1}`
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

func TestToTomlValue_NullReturnsError(t *testing.T) {
	_, err := toTomlValue(nil, "test.path")
	if err == nil {
		t.Fatal("expected error for null value")
	}
	if err.Error() != "Codex config override at test.path cannot be null" {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestToTomlValue_InfiniteNumberReturnsError(t *testing.T) {
	inf := math.Inf(1)
	_, err := toTomlValue(inf, "num")
	if err == nil {
		t.Fatal("expected error for infinite number")
	}
}

func TestToTomlValue_FormatsScientificNotationLikeJS(t *testing.T) {
	result, err := toTomlValue(1e-7, "num")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "1e-7" {
		t.Fatalf("expected %q, got %q", "1e-7", result)
	}
}

func TestFormatTomlKey_BareKey(t *testing.T) {
	result := formatTomlKey("simple_key-1")
	if result != "simple_key-1" {
		t.Fatalf("expected bare key, got %q", result)
	}
}

func TestFormatTomlKey_QuotedKey(t *testing.T) {
	result := formatTomlKey("key with spaces")
	if result != `"key with spaces"` {
		t.Fatalf("expected quoted key, got %q", result)
	}
}

func TestFormatTomlKey_QuotedKeySpecialChar(t *testing.T) {
	result := formatTomlKey("key.dotted")
	if result != `"key.dotted"` {
		t.Fatalf("expected quoted key, got %q", result)
	}
}

func TestSerializeConfigOverrides_EmptyKeyError(t *testing.T) {
	config := CodexConfigObject{
		"": "value",
	}
	_, err := serializeConfigOverrides(config)
	if err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestToTomlValue_NestedArray(t *testing.T) {
	val := []interface{}{
		[]interface{}{"a", "b"},
		float64(1),
	}
	result, err := toTomlValue(val, "arr")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `[["a", "b"], 1]`
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

func TestToTomlValue_UnsupportedType(t *testing.T) {
	_, err := toTomlValue(complex(1, 2), "bad")
	if err == nil {
		t.Fatal("expected error for unsupported type")
	}
}

func TestIsPlainObject(t *testing.T) {
	tests := []struct {
		name   string
		value  interface{}
		expect bool
	}{
		{"nil", nil, false},
		{"string", "hello", false},
		{"number", float64(1), false},
		{"bool", true, false},
		{"slice", []interface{}{}, false},
		{"map", map[string]interface{}{}, true},
		{"map with values", map[string]interface{}{"a": "b"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isPlainObject(tt.value); got != tt.expect {
				t.Fatalf("isPlainObject(%v) = %v, want %v", tt.value, got, tt.expect)
			}
		})
	}
}
