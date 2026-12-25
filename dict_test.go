package sprig

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDict(t *testing.T) {
	tpl := `{{$d := dict 1 2 "three" "four" 5}}{{range $k, $v := $d}}{{$k}}{{$v}}{{end}}`
	out, err := runRaw(tpl, nil)
	if err != nil {
		t.Error(err)
	}
	if len(out) != 12 {
		t.Errorf("Expected length 12, got %d", len(out))
	}
	// dict does not guarantee ordering because it is backed by a map.
	if !strings.Contains(out, "12") {
		t.Error("Expected grouping 12")
	}
	if !strings.Contains(out, "threefour") {
		t.Error("Expected grouping threefour")
	}
	if !strings.Contains(out, "5") {
		t.Error("Expected 5")
	}
	tpl = `{{$t := dict "I" "shot" "the" "albatross"}}{{$t.the}} {{$t.I}}`
	if err := runt(tpl, "albatross shot"); err != nil {
		t.Error(err)
	}
}

func TestUnset(t *testing.T) {
	tpl := `{{- $d := dict "one" 1 "two" 222222 -}}
	{{- $_ := unset $d "two" -}}
	{{- range $k, $v := $d}}{{$k}}{{$v}}{{- end -}}
	`

	expect := "one1"
	if err := runt(tpl, expect); err != nil {
		t.Error(err)
	}
}
func TestHasKey(t *testing.T) {
	tpl := `{{- $d := dict "one" 1 "two" 222222 -}}
	{{- if hasKey $d "one" -}}1{{- end -}}
	`

	expect := "1"
	if err := runt(tpl, expect); err != nil {
		t.Error(err)
	}
}

func TestPluck(t *testing.T) {
	tpl := `
	{{- $d := dict "one" 1 "two" 222222 -}}
	{{- $d2 := dict "one" 1 "two" 33333 -}}
	{{- $d3 := dict "one" 1 -}}
	{{- $d4 := dict "one" 1 "two" 4444 -}}
	{{- pluck "two" $d $d2 $d3 $d4 -}}
	`

	expect := "[222222 33333 4444]"
	if err := runt(tpl, expect); err != nil {
		t.Error(err)
	}
}

func TestKeys(t *testing.T) {
	tests := map[string]string{
		`{{ dict "foo" 1 "bar" 2 | keys | sortAlpha }}`: "[bar foo]",
		`{{ dict | keys }}`:                             "[]",
		`{{ keys (dict "foo" 1) (dict "bar" 2) (dict "bar" 3) | uniq | sortAlpha }}`: "[bar foo]",
	}
	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestPick(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "one" 1 "two" 222222 }}{{ pick $d "two" | len -}}`:               "1",
		`{{- $d := dict "one" 1 "two" 222222 }}{{ pick $d "two" -}}`:                     "map[two:222222]",
		`{{- $d := dict "one" 1 "two" 222222 }}{{ pick $d "one" "two" | len -}}`:         "2",
		`{{- $d := dict "one" 1 "two" 222222 }}{{ pick $d "one" "two" "three" | len -}}`: "2",
		`{{- $d := dict }}{{ pick $d "two" | len -}}`:                                    "0",
	}
	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}
func TestOmit(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "one" 1 "two" 222222 }}{{ omit $d "one" | len -}}`:         "1",
		`{{- $d := dict "one" 1 "two" 222222 }}{{ omit $d "one" -}}`:               "map[two:222222]",
		`{{- $d := dict "one" 1 "two" 222222 }}{{ omit $d "one" "two" | len -}}`:   "0",
		`{{- $d := dict "one" 1 "two" 222222 }}{{ omit $d "two" "three" | len -}}`: "1",
		`{{- $d := dict }}{{ omit $d "two" | len -}}`:                              "0",
	}
	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestGet(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "one" 1 }}{{ get $d "one" -}}`:           "1",
		`{{- $d := dict "one" 1 "two" "2" }}{{ get $d "two" -}}`: "2",
		`{{- $d := dict }}{{ get $d "two" -}}`:                   "",
	}
	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestSet(t *testing.T) {
	tpl := `{{- $d := dict "one" 1 "two" 222222 -}}
	{{- $_ := set $d "two" 2 -}}
	{{- $_ := set $d "three" 3 -}}
	{{- if hasKey $d "one" -}}{{$d.one}}{{- end -}}
	{{- if hasKey $d "two" -}}{{$d.two}}{{- end -}}
	{{- if hasKey $d "three" -}}{{$d.three}}{{- end -}}
	`

	expect := "123"
	if err := runt(tpl, expect); err != nil {
		t.Error(err)
	}
}

func TestMerge(t *testing.T) {
	dict := map[string]interface{}{
		"src2": map[string]interface{}{
			"h": 10,
			"i": "i",
			"j": "j",
		},
		"src1": map[string]interface{}{
			"a": 1,
			"b": 2,
			"d": map[string]interface{}{
				"e": "four",
			},
			"g": []int{6, 7},
			"i": "aye",
			"j": "jay",
			"k": map[string]interface{}{
				"l": false,
			},
		},
		"dst": map[string]interface{}{
			"a": "one",
			"c": 3,
			"d": map[string]interface{}{
				"f": 5,
			},
			"g": []int{8, 9},
			"i": "eye",
			"k": map[string]interface{}{
				"l": true,
			},
		},
	}
	tpl := `{{merge .dst .src1 .src2}}`
	_, err := runRaw(tpl, dict)
	if err != nil {
		t.Error(err)
	}
	expected := map[string]interface{}{
		"a": "one", // key overridden
		"b": 2,     // merged from src1
		"c": 3,     // merged from dst
		"d": map[string]interface{}{ // deep merge
			"e": "four",
			"f": 5,
		},
		"g": []int{8, 9}, // overridden - arrays are not merged
		"h": 10,          // merged from src2
		"i": "eye",       // overridden twice
		"j": "jay",       // overridden and merged
		"k": map[string]interface{}{
			"l": true, // overridden
		},
	}
	assert.Equal(t, expected, dict["dst"])
}

func TestMergeOverwrite(t *testing.T) {
	dict := map[string]interface{}{
		"src2": map[string]interface{}{
			"h": 10,
			"i": "i",
			"j": "j",
		},
		"src1": map[string]interface{}{
			"a": 1,
			"b": 2,
			"d": map[string]interface{}{
				"e": "four",
			},
			"g": []int{6, 7},
			"i": "aye",
			"j": "jay",
			"k": map[string]interface{}{
				"l": false,
			},
		},
		"dst": map[string]interface{}{
			"a": "one",
			"c": 3,
			"d": map[string]interface{}{
				"f": 5,
			},
			"g": []int{8, 9},
			"i": "eye",
			"k": map[string]interface{}{
				"l": true,
			},
		},
	}
	tpl := `{{mergeOverwrite .dst .src1 .src2}}`
	_, err := runRaw(tpl, dict)
	if err != nil {
		t.Error(err)
	}
	expected := map[string]interface{}{
		"a": 1, // key overwritten from src1
		"b": 2, // merged from src1
		"c": 3, // merged from dst
		"d": map[string]interface{}{ // deep merge
			"e": "four",
			"f": 5,
		},
		"g": []int{6, 7}, // overwritten src1 wins
		"h": 10,          // merged from src2
		"i": "i",         // overwritten twice src2 wins
		"j": "j",         // overwritten twice src2 wins
		"k": map[string]interface{}{ // deep merge
			"l": false, // overwritten src1 wins
		},
	}
	assert.Equal(t, expected, dict["dst"])
}

func TestValues(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "a" 1 "b" 2 }}{{ values $d | sortAlpha | join "," }}`:       "1,2",
		`{{- $d := dict "a" "first" "b" 2 }}{{ values $d | sortAlpha | join "," }}`: "2,first",
	}

	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestDeepCopy(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "a" 1 "b" 2 | deepCopy }}{{ values $d | sortAlpha | join "," }}`: "1,2",
		`{{- $d := dict "a" 1 "b" 2 | deepCopy }}{{ keys $d | sortAlpha | join "," }}`:   "a,b",
		`{{- $one := dict "foo" (dict "bar" "baz") "qux" true -}}{{ deepCopy $one }}`:    "map[foo:map[bar:baz] qux:true]",
	}

	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestMustDeepCopy(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "a" 1 "b" 2 | mustDeepCopy }}{{ values $d | sortAlpha | join "," }}`: "1,2",
		`{{- $d := dict "a" 1 "b" 2 | mustDeepCopy }}{{ keys $d | sortAlpha | join "," }}`:   "a,b",
		`{{- $one := dict "foo" (dict "bar" "baz") "qux" true -}}{{ mustDeepCopy $one }}`:    "map[foo:map[bar:baz] qux:true]",
	}

	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestDig(t *testing.T) {
	tests := map[string]string{
		`{{- $d := dict "a" (dict "b" (dict "c" 1)) }}{{ dig "a" "b" "c" "" $d }}`:  "1",
		`{{- $d := dict "a" (dict "b" (dict "c" 1)) }}{{ dig "a" "b" "z" "2" $d }}`: "2",
		`{{ dict "a" 1 | dig "a" "" }}`:                                             "1",
		`{{ dict "a" 1 | dig "z" "2" }}`:                                            "2",
	}

	for tpl, expect := range tests {
		if err := runt(tpl, expect); err != nil {
			t.Error(err)
		}
	}
}

func TestDigCustomMapsAndNil(t *testing.T) {
	type customValues map[string]interface{}
	type customStringMap map[string]string
	type customKey string

	var nilValues customValues
	var nilValuesPtr *customValues
	var nilValuesPtrPtr **customValues
	var nilStrMap map[string]string
	ptrValues := &customValues{"k": "from-ptr"}
	ptrToNilValues := &nilValues

	data := customValues{
		"Values": customValues{
			"argo-cd": customValues{
				"redis-ha": map[string]interface{}{
					"enabled": true,
				},
			},
			"nestedPtr":      ptrValues,
			"nilPtr":         nilValuesPtr,
			"nilPtrPtr":      nilValuesPtrPtr,
			"ptrToNilValues": ptrToNilValues,
			"nilMap":         nilValues,
			"nilStrMap":      nilStrMap,
			"nullSub":        nil,
			"strMap":         map[string]string{"foo": "bar"},
			"customStr":      customStringMap{"x": "y"},
			"typedMaps": map[string]customValues{
				"sub": {"inner": "found"},
			},
			"customKeyMap": map[customKey]interface{}{
				"present": "ok",
				"nullVal": nil,
			},
			"zeroVal":  0,
			"falseVal": false,
		},
	}

	tests := map[string]string{
		`{{ dig "argo-cd" "redis-ha" "enabled" false .Values }}`:    "true",
		`{{ dig "argo-cd" "missing" "fallback" .Values }}`:          "fallback",
		`{{ .Values | dig "argo-cd" "redis-ha" "enabled" false }}`:  "true",
		`{{ dig "Values" "argo-cd" "redis-ha" "enabled" false . }}`: "true",
		`{{ dig "nestedPtr" "k" "fallback" .Values }}`:              "from-ptr",
		`{{ dig "nilPtr" "k" "fallback" .Values }}`:                 "fallback",
		`{{ dig "nilPtrPtr" "k" "fallback" .Values }}`:              "fallback",
		`{{ dig "ptrToNilValues" "k" "fallback" .Values }}`:         "fallback",
		`{{ dig "nilMap" "k" "fallback" .Values }}`:                 "fallback",
		`{{ dig "nilStrMap" "k" "fallback" .Values }}`:              "fallback",
		`{{ dig "nullSub" "k" "fallback" .Values }}`:                "fallback",
		`{{ dig "k" "fallback" nil }}`:                              "fallback",
		`{{ dig "k" "fallback" .Values.missing }}`:                  "fallback",
		`{{ dig "strMap" "foo" "fallback" .Values }}`:               "bar",
		`{{ dig "strMap" "missing" "fallback" .Values }}`:           "fallback",
		`{{ split "/" "alpha/beta" | dig "_1" "fallback" }}`:        "beta",
		`{{ dig "customStr" "x" "fallback" .Values }}`:              "y",
		`{{ dig "typedMaps" "sub" "inner" "fallback" .Values }}`:    "found",
		`{{ dig "customKeyMap" "present" "fallback" .Values }}`:     "ok",
		`{{ dig "customKeyMap" "missing" "fallback" .Values }}`:     "fallback",
		`{{ dig "zeroVal" "fallback" .Values }}`:                    "0",
		`{{ dig "falseVal" "fallback" .Values }}`:                   "false",
	}

	for tpl, expect := range tests {
		if err := runtv(tpl, expect, data); err != nil {
			t.Errorf("%s: %v", tpl, err)
		}
	}

	// Explicit nil at the leaf key should be returned as nil, not replaced by the default.
	got, err := dig("Values", "nullSub", "fallback", data)
	assert.NoError(t, err)
	assert.Nil(t, got)

	got, err = dig("Values", "customKeyMap", "nullVal", "fallback", data)
	assert.NoError(t, err)
	assert.Nil(t, got)
}

func TestDigErrors(t *testing.T) {
	var nilIntPtr *int
	var nilIntMapPtr *map[int]string
	n := 42

	cases := []struct {
		name string
		args []interface{}
		want string
	}{
		{
			name: "too few arguments",
			args: []interface{}{"a", "default"},
			want: "dig needs at least three arguments",
		},
		{
			name: "non-string key",
			args: []interface{}{123, "default", map[string]interface{}{"a": 1}},
			want: "dig key 1 must be a string",
		},
		{
			name: "non-map top level",
			args: []interface{}{"a", "default", 123},
			want: "cannot dig into int",
		},
		{
			name: "non-map intermediate",
			args: []interface{}{"a", "b", "default", map[string]interface{}{"a": "scalar"}},
			want: "cannot dig into string",
		},
		{
			name: "pointer to non-map",
			args: []interface{}{"a", "default", &n},
			want: "cannot dig into *int",
		},
		{
			name: "nil pointer to non-map",
			args: []interface{}{"a", "default", nilIntPtr},
			want: "cannot dig into *int",
		},
		{
			name: "non-string map keys",
			args: []interface{}{"a", "default", map[int]string{1: "x"}},
			want: "map keys must be strings",
		},
		{
			name: "nil pointer to non-string map",
			args: []interface{}{"a", "default", nilIntMapPtr},
			want: "cannot dig into *map[int]string: map keys must be strings",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				_, err := dig(tc.args...)
				assert.ErrorContains(t, err, tc.want)
			})
		})
	}

	_, err := runRaw(`{{ dig "a" "b" "default" (dict "a" "scalar") }}`, nil)
	assert.ErrorContains(t, err, "cannot dig into string")
}
