package thermal

import (
	"errors"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
)

type ZoneHistory = source.ZoneHistory

// NormalizePolicy is the policy as SetPolicy would store it, or the error a
// console command with that threshold pair would get.
func NormalizePolicy(p Policy) (Policy, error) {
	if r := source.ValidateThresholds(p); r != "" {
		return Policy{}, errors.New(r)
	}
	return policy.Normalize(p), nil
}
func NewZoneHistory() *ZoneHistory   { return &source.ZoneHistory{} }
func AllowedStyles() []string { return allowedStyleNames() }
func Substyles() []string     { return thermalRegistry.Substyles() }

var ThermalRegistry = thermalRegistry

func ThermalRegistryEnumerate() []interface{} {
	out := make([]interface{}, 0, len(thermalRegistry.Enumerate()))
	for _, s := range thermalRegistry.Enumerate() {
		out = append(out, s)
	}
	return out
}

var AllowedFGColors = source.FGColors.Allowed
var AllowedUnits = source.TempUnits.Allowed

func GetHistory(zoneID int) []float64         { return source.GetHistory(zoneID) }
// recordedZones are the zones RecordHistory has fed, so ResetHistoryState can
// clear them.
var recordedZones = map[int]bool{}

func RecordHistory(zoneID int, tempC float64) {
	recordedZones[zoneID] = true
	source.RecordHistory(zoneID, tempC)
}

func UpdateSnapshot(snap ThermalSnapshot) { source.UpdateSnapshot(snap) }

// ResetHistoryState clears every zone history RecordHistory fed, by filling
// its 64-sample window with zeros, which is what an empty history reads as.
func ResetHistoryState() {
	for id := range 32 { // zones the live sampler may have fed
		recordedZones[id] = true
	}
	for id := range recordedZones {
		for range 64 {
			source.RecordHistory(id, 0)
		}
	}
}
func ResetSnapshotState()                     { source.UpdateSnapshot(source.ThermalSnapshot{}) }
