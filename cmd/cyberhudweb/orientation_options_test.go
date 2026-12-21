package main

import (
	"reflect"
	"testing"
)

func TestOrientationOptionsNameEveryAdvertisedValue(t *testing.T) {
	got := orientationOptions([]string{"normal", "cw", "spin"})
	want := []OrientationOption{{"normal", "0°"}, {"cw", "90° cw"}, {"spin", "spin"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("orientationOptions = %v, want %v", got, want)
	}
}
