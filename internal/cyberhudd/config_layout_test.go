package cyberhudd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cyberhudd.json")
	data := `{"display": {"panel": "waveshare-1.3hat", "layout": {"main": [
		{"x": 0, "y": 0, "w": 240, "h": 120, "mode": "clock"},
		{"x": 0, "y": 120, "w": 240, "h": 120, "alias": "low", "modes": ["cpu", "load"]}
	]}}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	layouts := layoutsFromConfig(cfg)
	main := layouts["main"]
	if len(layouts) != 1 || len(main) != 2 {
		t.Fatalf("got %+v", layouts)
	}
	if main[0].W != 240 || main[0].H != 120 || main[0].Mode != "clock" {
		t.Errorf("entry 0 = %+v", main[0])
	}
	if main[1].Y != 120 || main[1].Alias != "low" || len(main[1].Modes) != 2 {
		t.Errorf("entry 1 = %+v", main[1])
	}
	if layoutsFromConfig(nil) != nil {
		t.Error("nil config: want nil layouts")
	}
}
