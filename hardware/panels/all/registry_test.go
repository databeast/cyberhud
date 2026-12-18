package all_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

// TestRegisteredEntriesValidate is the sweep over every registered panel and
// driver: each validates. (Register panics on one that does not, so this
// documents the rule and catches a definition registered around it.)
func TestRegisteredEntriesValidate(t *testing.T) {
	for _, name := range panels.Names() {
		def, err := panels.Get(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := def.Validate(); err != nil {
			t.Error(err)
		}
	}
	for _, id := range driver.Names() {
		def, _ := driver.Get(id)
		if err := def.Validate(); err != nil {
			t.Error(err)
		}
	}
}

const driverPrefix = "github.com/databeast/cyberhud/hardware/driver/"

// TestPanelFilesImportTheirDrivers checks that each panel file imports the
// driver package of every controller it names, so Go's init order registers
// the driver before the panel and Register's controller check holds.
func TestPanelFilesImportTheirDrivers(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "*", "panel.go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no panel files found")
	}
	fset := token.NewFileSet()
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		imported := map[string]bool{}
		for _, imp := range file.Imports {
			if p, err := strconv.Unquote(imp.Path.Value); err == nil {
				if pkg, ok := strings.CutPrefix(p, driverPrefix); ok {
					imported[pkg] = true
				}
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			key, ok := kv.Key.(*ast.Ident)
			lit, isLit := kv.Value.(*ast.BasicLit)
			if !ok || key.Name != "Controller" || !isLit || lit.Kind != token.STRING {
				return true
			}
			id, _ := strconv.Unquote(lit.Value)
			if pkg := strings.ReplaceAll(id, "-", "_"); !imported[pkg] {
				t.Errorf("%s: controller %q but no import of %s%s", f, id, driverPrefix, pkg)
			}
			return true
		})
	}
}

// noPPI are the panels that declare no PPI, on the panel or any screen. The
// list can only shrink: a panel that gains a PPI must leave it.
var noPPI = []string{
	"adafruit-15x7-charlieplex",
	"st7789-240x135",
	"st7789-240x240",
	"st7789-320x240",
	"waveshare-3.5-lcd-a",
}

// TestPanelsDeclarePPI fails on a panel with no PPI that is not allowlisted,
// and on an allowlisted panel that now has one.
func TestPanelsDeclarePPI(t *testing.T) {
	allowed := map[string]bool{}
	for _, n := range noPPI {
		allowed[n] = true
	}
	var missing []string
	for name, def := range panels.All() {
		has := def.PPI > 0
		for _, s := range def.Screens {
			has = has || s.PPI > 0
		}
		switch {
		case !has && !allowed[name]:
			missing = append(missing, name)
		case has && allowed[name]:
			t.Errorf("panel %q now declares a PPI: remove it from noPPI", name)
		}
	}
	sort.Strings(missing)
	for _, name := range missing {
		t.Errorf("panel %q declares no PPI", name)
	}
	for _, name := range noPPI {
		if _, err := panels.Get(name); err != nil {
			t.Errorf("noPPI lists %q, which is not registered: remove it", name)
		}
	}
}
