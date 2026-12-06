package zerolog

import (
	"reflect"
	"sync"
)

var (
	logObjectMarshalerType = reflect.TypeOf((*LogObjectMarshaler)(nil)).Elem()
	nestedLOMCache         sync.Map
)

func rewriteContainer(v reflect.Value, seen map[uintptr]struct{}) (interface{}, bool) {
	if !v.IsValid() {
		return nil, false
	}
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil, false
		}
		addr := v.Pointer()
		if _, ok := seen[addr]; ok {
			return nil, false
		}
		seen[addr] = struct{}{}
		return rewriteContainer(v.Elem(), seen)
	case reflect.Struct:
		return rewriteStruct(v, seen)
	case reflect.Slice, reflect.Array:
		return rewriteSlice(v, seen)
	case reflect.Map:
		return rewriteMap(v, seen)
	default:
		return nil, false
	}
}

func rewriteSlice(v reflect.Value, seen map[uintptr]struct{}) (interface{}, bool) {
	if v.Kind() == reflect.Slice && v.IsNil() {
		return nil, false
	}
	if !typeMayContainNestedLOM(v.Type()) {
		return nil, false
	}
	out := make([]interface{}, v.Len())
	changed := false
	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i)
		if nv, ok := rewriteFieldValue(elem, seen); ok {
			out[i] = nv.Interface()
			changed = true
			continue
		}
		if elem.CanInterface() {
			out[i] = elem.Interface()
		}
	}
	if !changed {
		return nil, false
	}
	return out, true
}

func rewriteMap(v reflect.Value, seen map[uintptr]struct{}) (interface{}, bool) {
	if v.IsNil() || v.Type().Key().Kind() != reflect.String {
		return nil, false
	}
	if !typeMayContainNestedLOM(v.Type()) {
		return nil, false
	}
	out := make(map[string]interface{}, v.Len())
	changed := false
	for _, key := range v.MapKeys() {
		elem := v.MapIndex(key)
		if nv, ok := rewriteFieldValue(elem, seen); ok {
			out[key.String()] = nv.Interface()
			changed = true
			continue
		}
		if elem.CanInterface() {
			out[key.String()] = elem.Interface()
		}
	}
	if !changed {
		return nil, false
	}
	return out, true
}

func typeMayContainNestedLOM(t reflect.Type) bool {
	if t == nil {
		return false
	}
	if cached, ok := nestedLOMCache.Load(t); ok {
		return cached.(bool)
	}
	result := typeMayContainNestedLOMSeen(t, map[reflect.Type]bool{})
	nestedLOMCache.Store(t, result)
	return result
}

func typeMayContainNestedLOMSeen(t reflect.Type, seen map[reflect.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		elem := t.Elem()
		if elem.Implements(logObjectMarshalerType) || elem.Kind() == reflect.Interface {
			return true
		}
		return typeMayContainNestedLOMSeen(elem, seen)
	case reflect.Map:
		return typeMayContainNestedLOMSeen(t.Elem(), seen)
	case reflect.Interface:
		return true
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" || f.Tag.Get("json") == "-" {
				continue
			}
			ft := f.Type
			if ft.Implements(logObjectMarshalerType) || ft.Kind() == reflect.Interface {
				return true
			}
			if typeMayContainNestedLOMSeen(ft, seen) {
				return true
			}
		}
	}
	return false
}
