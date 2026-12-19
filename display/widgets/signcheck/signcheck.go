// Package signcheck tests that a widget's render-cache signature covers every
// field its render reads. Widgets cache their last two renders keyed by that
// signature, so a field the signature misses makes the widget show a stale
// frame when only that field changes.
package signcheck

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// Covers fails t for every leaf of base, at any depth and exported or not,
// whose change leaves sign unchanged. A leaf is a number, bool, string,
// pointer, slice or interface; slices and pointers are also descended into.
//
// base must be populated: every slice non-empty, every pointer non-nil and
// every interface set, so each element is checked. An interface field is
// changed by swapping in a value from alternates of a different dynamic value,
// and by setting it nil. skip names fields, as dotted paths like
// "Gradient.Stops", that the render does not read.
func Covers[C any](t testing.TB, base C, sign func(C) uint64, alternates []any, skip ...string) {
	t.Helper()
	want := sign(base)
	skipped := map[string]bool{}
	for _, s := range skip {
		skipped[s] = true
	}
	root := reflect.ValueOf(&base).Elem()
	walk(t, root, nil, skipped, alternates, func(mutate func(reflect.Value)) uint64 {
		v := deepCopy(root)
		mutate(v)
		return sign(v.Interface().(C))
	}, want)
}

// variant builds a mutated deep copy of the root and returns its signature.
type variant func(mutate func(root reflect.Value)) uint64

func walk(t testing.TB, v reflect.Value, path []string, skipped map[string]bool, alternates []any, signOf variant, want uint64) {
	t.Helper()
	name := strings.Join(path, ".")
	if name != "" && skipped[name] {
		return
	}
	check := func(what string, mutate func(reflect.Value)) {
		t.Helper()
		if signOf(func(root reflect.Value) { mutate(settable(at(root, path))) }) == want {
			t.Errorf("signature ignores %s of %s", what, label(name))
		}
	}

	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			walk(t, v.Field(i), append(path[:len(path):len(path)], v.Type().Field(i).Name), skipped, alternates, signOf, want)
		}
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walk(t, v.Index(i), append(path[:len(path):len(path)], fmt.Sprintf("[%d]", i)), skipped, alternates, signOf, want)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		check("a change", func(f reflect.Value) { f.SetInt(f.Int() + 1) })
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		check("a change", func(f reflect.Value) { f.SetUint(f.Uint() + 1) })
	case reflect.Float32, reflect.Float64:
		check("a change", func(f reflect.Value) { f.SetFloat(f.Float() + 0.5) })
	case reflect.Bool:
		check("a change", func(f reflect.Value) { f.SetBool(!f.Bool()) })
	case reflect.String:
		check("a change", func(f reflect.Value) { f.SetString(f.String() + "x") })
	case reflect.Pointer:
		if v.IsNil() {
			t.Errorf("signcheck: %s is nil; populate it in base", label(name))
			return
		}
		check("setting it nil", func(f reflect.Value) { f.SetZero() })
		walk(t, v.Elem(), append(path[:len(path):len(path)], "*"), skipped, alternates, signOf, want)
	case reflect.Slice:
		if v.Len() == 0 {
			t.Errorf("signcheck: %s is empty; populate it in base", label(name))
			return
		}
		check("dropping its last element", func(f reflect.Value) { f.Set(f.Slice(0, f.Len()-1)) })
		for i := 0; i < v.Len(); i++ {
			walk(t, v.Index(i), append(path[:len(path):len(path)], fmt.Sprintf("[%d]", i)), skipped, alternates, signOf, want)
		}
	case reflect.Interface:
		if v.IsNil() {
			t.Errorf("signcheck: %s is nil; populate it in base", label(name))
			return
		}
		check("setting it nil", func(f reflect.Value) { f.SetZero() })
		cur := settable(v).Interface()
		swapped := false
		for _, alt := range alternates {
			av := reflect.ValueOf(alt)
			if !av.Type().AssignableTo(v.Type()) || reflect.DeepEqual(alt, cur) {
				continue
			}
			swapped = true
			check(fmt.Sprintf("swapping in %v", alt), func(f reflect.Value) { f.Set(av) })
			break
		}
		if !swapped {
			t.Errorf("signcheck: no alternate %s for %s; pass one", v.Type(), label(name))
		}
	default:
		t.Errorf("signcheck: %s has unsupported kind %s; skip it or extend signcheck", label(name), v.Kind())
	}
}

// at follows path from root to the value it names.
func at(root reflect.Value, path []string) reflect.Value {
	v := root
	for _, p := range path {
		switch {
		case p == "*":
			v = v.Elem()
		case strings.HasPrefix(p, "["):
			var i int
			fmt.Sscanf(p, "[%d]", &i)
			v = v.Index(i)
		default:
			v = v.FieldByName(p)
		}
	}
	return v
}

// settable returns v made writable, including an unexported field. v must be
// addressable.
func settable(v reflect.Value) reflect.Value {
	if v.CanSet() {
		return v
	}
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}

// deepCopy returns an addressable copy of v that shares no slice backing or
// pointee with it, so mutating the copy leaves base untouched.
func deepCopy(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	copyInto(out, v)
	return out
}

func copyInto(dst, src reflect.Value) {
	dst = settable(dst)
	switch src.Kind() {
	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			copyInto(dst.Field(i), src.Field(i))
		}
	case reflect.Array:
		for i := 0; i < src.Len(); i++ {
			copyInto(dst.Index(i), src.Index(i))
		}
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		s := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			copyInto(s.Index(i), src.Index(i))
		}
		dst.Set(s)
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		p := reflect.New(src.Type().Elem())
		copyInto(p.Elem(), src.Elem())
		dst.Set(p)
	default:
		dst.Set(settable(src))
	}
}

func label(name string) string {
	if name == "" {
		return "the config"
	}
	return name
}
