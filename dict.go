package sprig

import (
	"errors"
	"fmt"
	"reflect"

	"dario.cat/mergo"
	"github.com/mitchellh/copystructure"
)

func get(d map[string]interface{}, key string) interface{} {
	if val, ok := d[key]; ok {
		return val
	}
	return ""
}

func set(d map[string]interface{}, key string, value interface{}) map[string]interface{} {
	d[key] = value
	return d
}

func unset(d map[string]interface{}, key string) map[string]interface{} {
	delete(d, key)
	return d
}

func hasKey(d map[string]interface{}, key string) bool {
	_, ok := d[key]
	return ok
}

func pluck(key string, d ...map[string]interface{}) []interface{} {
	res := []interface{}{}
	for _, dict := range d {
		if val, ok := dict[key]; ok {
			res = append(res, val)
		}
	}
	return res
}

func keys(dicts ...map[string]interface{}) []string {
	k := []string{}
	for _, dict := range dicts {
		for key := range dict {
			k = append(k, key)
		}
	}
	return k
}

func pick(dict map[string]interface{}, keys ...string) map[string]interface{} {
	res := map[string]interface{}{}
	for _, k := range keys {
		if v, ok := dict[k]; ok {
			res[k] = v
		}
	}
	return res
}

func omit(dict map[string]interface{}, keys ...string) map[string]interface{} {
	res := map[string]interface{}{}

	omit := make(map[string]bool, len(keys))
	for _, k := range keys {
		omit[k] = true
	}

	for k, v := range dict {
		if _, ok := omit[k]; !ok {
			res[k] = v
		}
	}
	return res
}

func dict(v ...interface{}) map[string]interface{} {
	dict := map[string]interface{}{}
	lenv := len(v)
	for i := 0; i < lenv; i += 2 {
		key := strval(v[i])
		if i+1 >= lenv {
			dict[key] = ""
			continue
		}
		dict[key] = v[i+1]
	}
	return dict
}

func merge(dst map[string]interface{}, srcs ...map[string]interface{}) interface{} {
	for _, src := range srcs {
		if err := mergo.Merge(&dst, src); err != nil {
			// Swallow errors inside of a template.
			return ""
		}
	}
	return dst
}

func mustMerge(dst map[string]interface{}, srcs ...map[string]interface{}) (interface{}, error) {
	for _, src := range srcs {
		if err := mergo.Merge(&dst, src); err != nil {
			return nil, err
		}
	}
	return dst, nil
}

func mergeOverwrite(dst map[string]interface{}, srcs ...map[string]interface{}) interface{} {
	for _, src := range srcs {
		if err := mergo.MergeWithOverwrite(&dst, src); err != nil {
			// Swallow errors inside of a template.
			return ""
		}
	}
	return dst
}

func mustMergeOverwrite(dst map[string]interface{}, srcs ...map[string]interface{}) (interface{}, error) {
	for _, src := range srcs {
		if err := mergo.MergeWithOverwrite(&dst, src); err != nil {
			return nil, err
		}
	}
	return dst, nil
}

func values(dict map[string]interface{}) []interface{} {
	values := []interface{}{}
	for _, value := range dict {
		values = append(values, value)
	}

	return values
}

func deepCopy(i interface{}) interface{} {
	c, err := mustDeepCopy(i)
	if err != nil {
		panic("deepCopy error: " + err.Error())
	}

	return c
}

func mustDeepCopy(i interface{}) (interface{}, error) {
	return copystructure.Copy(i)
}

var mapStringInterfaceType = reflect.TypeOf((map[string]interface{})(nil))

func dig(ps ...interface{}) (interface{}, error) {
	if len(ps) < 3 {
		return nil, errors.New("dig needs at least three arguments")
	}
	dict := ps[len(ps)-1]
	def := ps[len(ps)-2]
	ks := make([]string, len(ps)-2)
	for i := 0; i < len(ks); i++ {
		k, ok := ps[i].(string)
		if !ok {
			return nil, fmt.Errorf("dig key %d must be a string, got %T", i+1, ps[i])
		}
		ks[i] = k
	}

	return digFromDict(dict, def, ks)
}

func digFromDict(dict interface{}, d interface{}, ks []string) (interface{}, error) {
	cur := dict
	for _, k := range ks {
		step, has, err := digLookup(cur, k)
		if err != nil {
			return nil, err
		}
		if !has {
			return d, nil
		}
		cur = step
	}
	return cur, nil
}

func digLookup(dict interface{}, key string) (interface{}, bool, error) {
	if dict == nil {
		return nil, false, nil
	}
	if m, ok := dict.(map[string]interface{}); ok {
		v, has := m[key]
		return v, has, nil
	}

	rv := reflect.ValueOf(dict)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			t := rv.Type().Elem()
			for t.Kind() == reflect.Ptr {
				t = t.Elem()
			}
			if t.Kind() != reflect.Map {
				return nil, false, fmt.Errorf("cannot dig into %T", dict)
			}
			if t.Key().Kind() != reflect.String {
				return nil, false, fmt.Errorf("cannot dig into %T: map keys must be strings", dict)
			}
			return nil, false, nil
		}
		rv = rv.Elem()
	}

	if rv.Kind() != reflect.Map {
		return nil, false, fmt.Errorf("cannot dig into %T", dict)
	}
	if rv.Type().Key().Kind() != reflect.String {
		return nil, false, fmt.Errorf("cannot dig into %T: map keys must be strings", dict)
	}
	if rv.Type().AssignableTo(mapStringInterfaceType) {
		m := rv.Convert(mapStringInterfaceType).Interface().(map[string]interface{})
		v, has := m[key]
		return v, has, nil
	}
	if rv.IsNil() {
		return nil, false, nil
	}

	kv := reflect.ValueOf(key)
	if rv.Type().Key() != kv.Type() {
		kv = kv.Convert(rv.Type().Key())
	}
	mv := rv.MapIndex(kv)
	if !mv.IsValid() {
		return nil, false, nil
	}
	return mv.Interface(), true, nil
}
