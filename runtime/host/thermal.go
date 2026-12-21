package host

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ThermalRoot is the sysfs directory the host's thermal zones are listed
// under.
const ThermalRoot = "/sys/class/thermal"

// maxTrips is the most trip points read per zone.
const maxTrips = 20

// ThermalZone is one thermal zone's reading.
type ThermalZone struct {
	// ID is the zone's number (thermal_zone<ID>).
	ID int
	// Label is the zone's type, or its directory name when it reports none.
	Label string
	TempC float64
	Trips []ThermalTrip
}

// ThermalTrip is one of a zone's trip points.
type ThermalTrip struct {
	Type  string
	TempC float64
}

// ThermalZones reads every thermal zone the host lists, by ID. A zone whose
// temperature is unreadable is skipped.
func ThermalZones() ([]ThermalZone, error) { return ThermalZonesAt(ThermalRoot) }

// ThermalZonesAt is ThermalZones over the sysfs thermal class at dir, for a
// test pointing at a fake tree.
func ThermalZonesAt(dir string) ([]ThermalZone, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "thermal_zone*"))
	if err != nil {
		return nil, err
	}
	var zones []ThermalZone
	for _, zonePath := range matches {
		milli, ok := readMilli(filepath.Join(zonePath, "temp"))
		if !ok {
			continue
		}
		name := filepath.Base(zonePath)
		label := readAttr(zonePath, "type")
		if label == "" {
			label = name
		}
		zones = append(zones, ThermalZone{
			ID:    zoneID(name),
			Label: label,
			TempC: float64(milli) / 1000,
			Trips: readTrips(zonePath),
		})
	}
	sort.Slice(zones, func(i, j int) bool { return zones[i].ID < zones[j].ID })
	return zones, nil
}

// readTrips reads up to maxTrips trip points, in file-name order.
func readTrips(zonePath string) []ThermalTrip {
	matches, err := filepath.Glob(filepath.Join(zonePath, "trip_point_*_temp"))
	if err != nil || len(matches) == 0 {
		return nil
	}
	sort.Strings(matches)
	var trips []ThermalTrip
	for _, tempFile := range matches {
		if len(trips) >= maxTrips {
			break
		}
		milli, ok := readMilli(tempFile)
		if !ok {
			continue
		}
		typeFile := strings.TrimSuffix(tempFile, "_temp") + "_type"
		b, _ := os.ReadFile(typeFile)
		trips = append(trips, ThermalTrip{Type: strings.TrimSpace(string(b)), TempC: float64(milli) / 1000})
	}
	return trips
}

// readMilli reads an integer (millidegrees) from path.
func readMilli(path string) (int64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// zoneID is the number in a "thermal_zone<N>" name, or 0.
func zoneID(name string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(name, "thermal_zone"))
	if err != nil || !strings.HasPrefix(name, "thermal_zone") {
		return 0
	}
	return n
}
