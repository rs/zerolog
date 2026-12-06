package zerolog

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sync"
)

var (
	logObjectJSONType = reflect.TypeOf(logObjectJSON{})
	objectEmitsJSON   = sync.OnceValue(func() bool {
		b := appendObject(nil, probeObject{}, false, nil, nil)
		return len(b) > 0 && b[0] == '{'
	})
)

type probeObject struct{}

func (probeObject) MarshalZerologObject(*Event) {}

func marshalInterface(v interface{}) ([]byte, error) {
	if v != nil && objectEmitsJSON() {
		if rewritten, ok := rewriteNestedLogObjects(reflect.ValueOf(v)); ok {
			v = rewritten
		}
	}
	return jsonMarshalNoHTMLEscape(v)
}

func jsonMarshalNoHTMLEscape(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	b := buf.Bytes()
	if len(b) > 0 && b[len(b)-1] == '\n' {
		return b[:len(b)-1], nil
	}
	return b, nil
}

type logObjectJSON struct {
	raw json.RawMessage
}

func (o logObjectJSON) MarshalJSON() ([]byte, error) {
	if len(o.raw) == 0 {
		return []byte("null"), nil
	}
	return o.raw, nil
}

func logObjectJSONFrom(obj LogObjectMarshaler) (logObjectJSON, bool) {
	b := appendObject(nil, obj, false, nil, nil)
	if len(b) < 2 || b[0] != '{' || b[len(b)-1] != '}' {
		return logObjectJSON{}, false
	}
	return logObjectJSON{raw: b}, true
}

func logObjectOf(v reflect.Value) (LogObjectMarshaler, bool) {
	if !v.IsValid() || !v.CanInterface() {
		return nil, false
	}
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if v.IsNil() {
			return nil, false
		}
	}
	obj, ok := v.Interface().(LogObjectMarshaler)
	if !ok || obj == nil {
		return nil, false
	}
	return obj, true
}

func rewriteNestedLogObjects(v reflect.Value) (interface{}, bool) {
	return rewriteStructTree(v, map[uintptr]struct{}{})
}

func rewriteStructTree(v reflect.Value, seen map[uintptr]struct{}) (interface{}, bool) {
	if !v.IsValid() {
		return nil, false
	}
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, false
		}
		addr := v.Pointer()
		if _, ok := seen[addr]; ok {
			return nil, false
		}
		seen[addr] = struct{}{}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, false
	}
	return rewriteStruct(v, seen)
}

func rewriteFieldValue(fv reflect.Value, seen map[uintptr]struct{}) (reflect.Value, bool) {
	if obj, ok := logObjectOf(fv); ok {
		wrapped, ok := logObjectJSONFrom(obj)
		if !ok {
			return fv, false
		}
		return reflect.ValueOf(wrapped), true
	}
	rewritten, ok := rewriteContainer(fv, seen)
	if !ok {
		return fv, false
	}
	return reflect.ValueOf(rewritten), true
}

func rewriteStruct(v reflect.Value, seen map[uintptr]struct{}) (interface{}, bool) {
	t := v.Type()
	if !typeMayContainNestedLOM(t) {
		return nil, false
	}
	fields := make([]reflect.StructField, 0, t.NumField())
	values := make([]reflect.Value, 0, t.NumField())
	changed := false
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.PkgPath != "" || sf.Tag.Get("json") == "-" {
			continue
		}
		fv := v.Field(i)
		nv, fieldChanged := rewriteFieldValue(fv, seen)
		if fieldChanged {
			changed = true
			sf.Type = nv.Type()
			if sf.Anonymous && nv.Type() == logObjectJSONType {
				sf.Anonymous = false
			}
			fv = nv
		}
		sf.Index = nil
		fields = append(fields, sf)
		values = append(values, fv)
	}
	if !changed {
		return nil, false
	}
	out := reflect.New(reflect.StructOf(fields)).Elem()
	for i := range values {
		out.Field(i).Set(values[i])
	}
	return out.Interface(), true
}
