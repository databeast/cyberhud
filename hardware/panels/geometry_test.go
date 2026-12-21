package panels

import (
	"reflect"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
)

// TestGeometryHoldsNoDriverConfig checks that what the runtime knows of a
// screen carries none of the driver configuration only hardware setup reads.
func TestGeometryHoldsNoDriverConfig(t *testing.T) {
	cfg := reflect.TypeOf(driver.DriverConfig{})
	var walk func(reflect.Type, string)
	walk = func(tp reflect.Type, path string) {
		switch tp.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
			walk(tp.Elem(), path)
			return
		case reflect.Struct:
		default:
			return
		}
		if tp == cfg {
			t.Errorf("Geometry%s holds a driver.DriverConfig", path)
			return
		}
		for i := 0; i < tp.NumField(); i++ {
			f := tp.Field(i)
			walk(f.Type, path+"."+f.Name)
		}
	}
	walk(reflect.TypeOf(Geometry{}), "")
}
