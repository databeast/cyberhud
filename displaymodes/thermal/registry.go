package thermal

import (
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/displaymodes/thermal/styles"
	"github.com/databeast/cyberhud/display/style"
)

// thermalRegistry is the style registry for the thermal display mode.
// Styles are grouped by capability class, then by resolution. Every style is a
// layout variant of its resolution; the main variant (thermometer on portrait
// panels, overview elsewhere) is registered first in its group so it wins
// fitness ties, and the remaining variants follow as its sub-styles.
var thermalRegistry = style.NewRegistry[source.View](
	// MonoSlow
	// 122x250 (main: overview)
	styles.MonoSlow122x250OverviewStyle,
	// 200x200 (main: overview)
	styles.MonoSlow200x200OverviewStyle,
	styles.MonoSlow200x200CompactStyle,
	// 250x122 (main: overview)
	styles.MonoSlow250x122OverviewStyle,
	styles.MonoSlow250x122CompactStyle,
	// 32x128 (main: minimal)
	styles.MonoSlow32x128MinimalStyle,
	// 64x128 (main: thermometer)
	styles.MonoSlow64x128ThermometerStyle,
	styles.MonoSlow64x128SparkStyle,
	styles.MonoSlow64x128HeatmapStyle,
	styles.MonoSlow64x128LEDsStyle,
	styles.MonoSlow64x128AvgThermoStyle,
	styles.MonoSlow64x128MinimalStyle,
	// 80x160 (main: thermometer)
	styles.MonoSlow80x160ThermometerStyle,
	styles.MonoSlow80x160SparkStyle,
	styles.MonoSlow80x160HeatmapStyle,
	styles.MonoSlow80x160LEDsStyle,
	styles.MonoSlow80x160AvgThermoStyle,
	styles.MonoSlow80x160MinimalStyle,
	// 128x32 (main: minimal)
	styles.MonoSlow128x32MinimalStyle,
	styles.MonoSlow128x32CompactStyle,
	// 128x64 (main: overview)
	styles.MonoSlow128x64OverviewStyle,
	styles.MonoSlow128x64DetailStyle,
	styles.MonoSlow128x64GraphStyle,
	styles.MonoSlow128x64MinimalStyle,
	styles.MonoSlow128x64CompactStyle,
	// 128x128 (main: overview)
	styles.MonoSlow128x128OverviewStyle,
	styles.MonoSlow128x128DetailStyle,
	styles.MonoSlow128x128GraphStyle,
	styles.MonoSlow128x128MinimalStyle,
	styles.MonoSlow128x128CompactStyle,
	// 128x160 (main: thermometer)
	styles.MonoSlow128x160ThermometerStyle,
	styles.MonoSlow128x160SparkStyle,
	styles.MonoSlow128x160HeatmapStyle,
	styles.MonoSlow128x160LEDsStyle,
	styles.MonoSlow128x160AvgThermoStyle,
	styles.MonoSlow128x160MinimalStyle,
	styles.MonoSlow128x160CompactStyle,
	// 135x240 (main: thermometer)
	styles.MonoSlow135x240ThermometerStyle,
	styles.MonoSlow135x240SparkStyle,
	styles.MonoSlow135x240HeatmapStyle,
	styles.MonoSlow135x240LEDsStyle,
	styles.MonoSlow135x240AvgThermoStyle,
	styles.MonoSlow135x240MinimalStyle,
	styles.MonoSlow135x240CompactStyle,
	// 160x80 (main: overview)
	styles.MonoSlow160x80OverviewStyle,
	styles.MonoSlow160x80DetailStyle,
	styles.MonoSlow160x80GraphStyle,
	styles.MonoSlow160x80MinimalStyle,
	styles.MonoSlow160x80CompactStyle,
	// 160x128 (main: overview)
	styles.MonoSlow160x128OverviewStyle,
	styles.MonoSlow160x128DetailStyle,
	styles.MonoSlow160x128GraphStyle,
	styles.MonoSlow160x128MinimalStyle,
	styles.MonoSlow160x128CompactStyle,
	// 240x135 (main: overview)
	styles.MonoSlow240x135OverviewStyle,
	styles.MonoSlow240x135DetailStyle,
	styles.MonoSlow240x135GraphStyle,
	styles.MonoSlow240x135MinimalStyle,
	styles.MonoSlow240x135CompactStyle,
	// 240x240 (main: overview)
	styles.MonoSlow240x240OverviewStyle,
	styles.MonoSlow240x240DetailStyle,
	styles.MonoSlow240x240GraphStyle,
	styles.MonoSlow240x240MinimalStyle,
	// 240x320 (main: thermometer)
	styles.MonoSlow240x320ThermometerStyle,
	styles.MonoSlow240x320SparkStyle,
	styles.MonoSlow240x320HeatmapStyle,
	styles.MonoSlow240x320LEDsStyle,
	styles.MonoSlow240x320AvgThermoStyle,
	styles.MonoSlow240x320MinimalStyle,
	// 320x240 (main: overview)
	styles.MonoSlow320x240OverviewStyle,
	styles.MonoSlow320x240DetailStyle,
	styles.MonoSlow320x240GraphStyle,
	styles.MonoSlow320x240MinimalStyle,
	// 320x480 (main: thermometer)
	styles.MonoSlow320x480ThermometerStyle,
	styles.MonoSlow320x480SparkStyle,
	styles.MonoSlow320x480HeatmapStyle,
	styles.MonoSlow320x480LEDsStyle,
	styles.MonoSlow320x480AvgThermoStyle,
	styles.MonoSlow320x480MinimalStyle,
	// 480x320 (main: overview)
	styles.MonoSlow480x320OverviewStyle,
	styles.MonoSlow480x320DetailStyle,
	styles.MonoSlow480x320GraphStyle,
	styles.MonoSlow480x320MinimalStyle,
	// 800x480 (main: overview)
	styles.MonoSlow800x480OverviewStyle,
	styles.MonoSlow800x480DetailStyle,
	styles.MonoSlow800x480GraphStyle,
	styles.MonoSlow800x480MinimalStyle,

	// MonoFast
	// 168x144 (main: overview)
	styles.MonoFast168x144OverviewStyle,
	styles.MonoFast168x144CompactStyle,
	// 400x240 (main: overview)
	styles.MonoFast400x240OverviewStyle,
	// 32x128 (main: minimal)
	styles.MonoFast32x128MinimalStyle,
	// 64x128 (main: thermometer)
	styles.MonoFast64x128ThermometerStyle,
	styles.MonoFast64x128SparkStyle,
	styles.MonoFast64x128HeatmapStyle,
	styles.MonoFast64x128LEDsStyle,
	styles.MonoFast64x128AvgThermoStyle,
	styles.MonoFast64x128MinimalStyle,
	// 128x32 (main: minimal)
	styles.MonoFast128x32MinimalStyle,
	styles.MonoFast128x32CompactStyle,
	// 128x64 (main: overview)
	styles.MonoFast128x64OverviewStyle,
	styles.MonoFast128x64TimegraphStyle,
	styles.MonoFast128x64DetailStyle,
	styles.MonoFast128x64GraphStyle,
	styles.MonoFast128x64MinimalStyle,
	styles.MonoFast128x64CompactStyle,
	// 128x128 (main: overview)
	styles.MonoFast128x128OverviewStyle,
	styles.MonoFast128x128DetailStyle,
	styles.MonoFast128x128TimegraphStyle,
	styles.MonoFast128x128GraphStyle,
	styles.MonoFast128x128MinimalStyle,
	styles.MonoFast128x128CompactStyle,

	// GrayscaleSlow
	// 32x128 (main: minimal)
	styles.GrayscaleSlow32x128MinimalStyle,
	// 64x128 (main: thermometer)
	styles.GrayscaleSlow64x128ThermometerStyle,
	styles.GrayscaleSlow64x128SparkStyle,
	styles.GrayscaleSlow64x128HeatmapStyle,
	styles.GrayscaleSlow64x128LEDsStyle,
	styles.GrayscaleSlow64x128AvgThermoStyle,
	styles.GrayscaleSlow64x128MinimalStyle,
	// 80x160 (main: thermometer)
	styles.GrayscaleSlow80x160ThermometerStyle,
	styles.GrayscaleSlow80x160SparkStyle,
	styles.GrayscaleSlow80x160HeatmapStyle,
	styles.GrayscaleSlow80x160LEDsStyle,
	styles.GrayscaleSlow80x160AvgThermoStyle,
	styles.GrayscaleSlow80x160MinimalStyle,
	// 104x212 (main: thermometer)
	styles.GrayscaleSlow104x212ThermometerStyle,
	styles.GrayscaleSlow104x212SparkStyle,
	styles.GrayscaleSlow104x212HeatmapStyle,
	styles.GrayscaleSlow104x212LEDsStyle,
	styles.GrayscaleSlow104x212AvgThermoStyle,
	styles.GrayscaleSlow104x212MinimalStyle,
	// 122x250 (main: thermometer)
	styles.GrayscaleSlow122x250ThermometerStyle,
	styles.GrayscaleSlow122x250SparkStyle,
	styles.GrayscaleSlow122x250HeatmapStyle,
	styles.GrayscaleSlow122x250LEDsStyle,
	styles.GrayscaleSlow122x250AvgThermoStyle,
	styles.GrayscaleSlow122x250MinimalStyle,
	// 128x32 (main: minimal)
	styles.GrayscaleSlow128x32MinimalStyle,
	styles.GrayscaleSlow128x32CompactStyle,
	// 128x64 (main: overview)
	styles.GrayscaleSlow128x64OverviewStyle,
	styles.GrayscaleSlow128x64DetailStyle,
	styles.GrayscaleSlow128x64GraphStyle,
	styles.GrayscaleSlow128x64MinimalStyle,
	styles.GrayscaleSlow128x64CompactStyle,
	// 128x128 (main: overview)
	styles.GrayscaleSlow128x128OverviewStyle,
	styles.GrayscaleSlow128x128DetailStyle,
	styles.GrayscaleSlow128x128GraphStyle,
	styles.GrayscaleSlow128x128MinimalStyle,
	styles.GrayscaleSlow128x128CompactStyle,
	// 128x160 (main: thermometer)
	styles.GrayscaleSlow128x160ThermometerStyle,
	styles.GrayscaleSlow128x160SparkStyle,
	styles.GrayscaleSlow128x160HeatmapStyle,
	styles.GrayscaleSlow128x160LEDsStyle,
	styles.GrayscaleSlow128x160AvgThermoStyle,
	styles.GrayscaleSlow128x160MinimalStyle,
	styles.GrayscaleSlow128x160CompactStyle,
	// 128x296 (main: thermometer)
	styles.GrayscaleSlow128x296ThermometerStyle,
	styles.GrayscaleSlow128x296SparkStyle,
	styles.GrayscaleSlow128x296HeatmapStyle,
	styles.GrayscaleSlow128x296LEDsStyle,
	styles.GrayscaleSlow128x296AvgThermoStyle,
	styles.GrayscaleSlow128x296MinimalStyle,
	styles.GrayscaleSlow128x296CompactStyle,
	// 135x240 (main: thermometer)
	styles.GrayscaleSlow135x240ThermometerStyle,
	styles.GrayscaleSlow135x240SparkStyle,
	styles.GrayscaleSlow135x240HeatmapStyle,
	styles.GrayscaleSlow135x240LEDsStyle,
	styles.GrayscaleSlow135x240AvgThermoStyle,
	styles.GrayscaleSlow135x240MinimalStyle,
	styles.GrayscaleSlow135x240CompactStyle,
	// 160x80 (main: overview)
	styles.GrayscaleSlow160x80OverviewStyle,
	styles.GrayscaleSlow160x80DetailStyle,
	styles.GrayscaleSlow160x80GraphStyle,
	styles.GrayscaleSlow160x80MinimalStyle,
	styles.GrayscaleSlow160x80CompactStyle,
	// 160x128 (main: overview)
	styles.GrayscaleSlow160x128OverviewStyle,
	styles.GrayscaleSlow160x128DetailStyle,
	styles.GrayscaleSlow160x128GraphStyle,
	styles.GrayscaleSlow160x128MinimalStyle,
	styles.GrayscaleSlow160x128CompactStyle,
	// 176x264 (main: thermometer)
	styles.GrayscaleSlow176x264ThermometerStyle,
	styles.GrayscaleSlow176x264SparkStyle,
	styles.GrayscaleSlow176x264HeatmapStyle,
	styles.GrayscaleSlow176x264LEDsStyle,
	styles.GrayscaleSlow176x264AvgThermoStyle,
	styles.GrayscaleSlow176x264MinimalStyle,
	styles.GrayscaleSlow176x264CompactStyle,
	// 200x200 (main: overview)
	styles.GrayscaleSlow200x200OverviewStyle,
	styles.GrayscaleSlow200x200DetailStyle,
	styles.GrayscaleSlow200x200GraphStyle,
	styles.GrayscaleSlow200x200MinimalStyle,
	styles.GrayscaleSlow200x200CompactStyle,
	// 212x104 (main: overview)
	styles.GrayscaleSlow212x104OverviewStyle,
	styles.GrayscaleSlow212x104DetailStyle,
	styles.GrayscaleSlow212x104GraphStyle,
	styles.GrayscaleSlow212x104MinimalStyle,
	styles.GrayscaleSlow212x104CompactStyle,
	// 240x135 (main: overview)
	styles.GrayscaleSlow240x135OverviewStyle,
	styles.GrayscaleSlow240x135DetailStyle,
	styles.GrayscaleSlow240x135GraphStyle,
	styles.GrayscaleSlow240x135MinimalStyle,
	styles.GrayscaleSlow240x135CompactStyle,
	// 240x240 (main: overview)
	styles.GrayscaleSlow240x240OverviewStyle,
	styles.GrayscaleSlow240x240DetailStyle,
	styles.GrayscaleSlow240x240GraphStyle,
	styles.GrayscaleSlow240x240MinimalStyle,
	// 240x320 (main: thermometer)
	styles.GrayscaleSlow240x320ThermometerStyle,
	styles.GrayscaleSlow240x320SparkStyle,
	styles.GrayscaleSlow240x320HeatmapStyle,
	styles.GrayscaleSlow240x320LEDsStyle,
	styles.GrayscaleSlow240x320AvgThermoStyle,
	styles.GrayscaleSlow240x320MinimalStyle,
	// 250x122 (main: overview)
	styles.GrayscaleSlow250x122OverviewStyle,
	styles.GrayscaleSlow250x122DetailStyle,
	styles.GrayscaleSlow250x122GraphStyle,
	styles.GrayscaleSlow250x122MinimalStyle,
	styles.GrayscaleSlow250x122CompactStyle,
	// 264x176 (main: overview)
	styles.GrayscaleSlow264x176OverviewStyle,
	styles.GrayscaleSlow264x176DetailStyle,
	styles.GrayscaleSlow264x176GraphStyle,
	styles.GrayscaleSlow264x176MinimalStyle,
	styles.GrayscaleSlow264x176CompactStyle,
	// 296x128 (main: overview)
	styles.GrayscaleSlow296x128OverviewStyle,
	styles.GrayscaleSlow296x128DetailStyle,
	styles.GrayscaleSlow296x128GraphStyle,
	styles.GrayscaleSlow296x128MinimalStyle,
	styles.GrayscaleSlow296x128CompactStyle,
	// 300x400 (main: thermometer)
	styles.GrayscaleSlow300x400ThermometerStyle,
	styles.GrayscaleSlow300x400SparkStyle,
	styles.GrayscaleSlow300x400HeatmapStyle,
	styles.GrayscaleSlow300x400LEDsStyle,
	styles.GrayscaleSlow300x400AvgThermoStyle,
	styles.GrayscaleSlow300x400MinimalStyle,
	// 320x240 (main: overview)
	styles.GrayscaleSlow320x240OverviewStyle,
	styles.GrayscaleSlow320x240DetailStyle,
	styles.GrayscaleSlow320x240GraphStyle,
	styles.GrayscaleSlow320x240MinimalStyle,
	// 320x480 (main: thermometer)
	styles.GrayscaleSlow320x480ThermometerStyle,
	styles.GrayscaleSlow320x480SparkStyle,
	styles.GrayscaleSlow320x480HeatmapStyle,
	styles.GrayscaleSlow320x480LEDsStyle,
	styles.GrayscaleSlow320x480AvgThermoStyle,
	styles.GrayscaleSlow320x480MinimalStyle,
	// 400x300 (main: overview)
	styles.GrayscaleSlow400x300OverviewStyle,
	styles.GrayscaleSlow400x300DetailStyle,
	styles.GrayscaleSlow400x300GraphStyle,
	styles.GrayscaleSlow400x300MinimalStyle,
	// 480x320 (main: overview)
	styles.GrayscaleSlow480x320OverviewStyle,
	styles.GrayscaleSlow480x320DetailStyle,
	styles.GrayscaleSlow480x320GraphStyle,
	styles.GrayscaleSlow480x320MinimalStyle,
	// 480x800 (main: thermometer)
	styles.GrayscaleSlow480x800ThermometerStyle,
	styles.GrayscaleSlow480x800SparkStyle,
	styles.GrayscaleSlow480x800HeatmapStyle,
	styles.GrayscaleSlow480x800LEDsStyle,
	styles.GrayscaleSlow480x800AvgThermoStyle,
	styles.GrayscaleSlow480x800MinimalStyle,
	// 800x480 (main: overview)
	styles.GrayscaleSlow800x480OverviewStyle,
	styles.GrayscaleSlow800x480DetailStyle,
	styles.GrayscaleSlow800x480GraphStyle,
	styles.GrayscaleSlow800x480MinimalStyle,

	// GrayscaleFast
	// 128x64 (main: overview)
	styles.GrayscaleFast128x64OverviewStyle,
	styles.GrayscaleFast128x64CompactStyle,
	// 80x160 (main: thermometer)
	styles.GrayscaleFast80x160ThermometerStyle,
	styles.GrayscaleFast80x160SparkStyle,
	styles.GrayscaleFast80x160HeatmapStyle,
	styles.GrayscaleFast80x160LEDsStyle,
	styles.GrayscaleFast80x160AvgThermoStyle,
	styles.GrayscaleFast80x160MinimalStyle,
	// 128x128 (main: overview)
	styles.GrayscaleFast128x128OverviewStyle,
	styles.GrayscaleFast128x128TimegraphStyle,
	styles.GrayscaleFast128x128DetailStyle,
	styles.GrayscaleFast128x128GraphStyle,
	styles.GrayscaleFast128x128MinimalStyle,
	styles.GrayscaleFast128x128CompactStyle,
	// 128x160 (main: thermometer)
	styles.GrayscaleFast128x160ThermometerStyle,
	styles.GrayscaleFast128x160SparkStyle,
	styles.GrayscaleFast128x160HeatmapStyle,
	styles.GrayscaleFast128x160LEDsStyle,
	styles.GrayscaleFast128x160AvgThermoStyle,
	styles.GrayscaleFast128x160MinimalStyle,
	styles.GrayscaleFast128x160CompactStyle,
	// 135x240 (main: thermometer)
	styles.GrayscaleFast135x240ThermometerStyle,
	styles.GrayscaleFast135x240SparkStyle,
	styles.GrayscaleFast135x240HeatmapStyle,
	styles.GrayscaleFast135x240LEDsStyle,
	styles.GrayscaleFast135x240AvgThermoStyle,
	styles.GrayscaleFast135x240MinimalStyle,
	styles.GrayscaleFast135x240CompactStyle,
	// 160x80 (main: overview)
	styles.GrayscaleFast160x80OverviewStyle,
	styles.GrayscaleFast160x80TimegraphStyle,
	styles.GrayscaleFast160x80DetailStyle,
	styles.GrayscaleFast160x80GraphStyle,
	styles.GrayscaleFast160x80MinimalStyle,
	styles.GrayscaleFast160x80CompactStyle,
	// 160x128 (main: overview)
	styles.GrayscaleFast160x128OverviewStyle,
	styles.GrayscaleFast160x128TimegraphStyle,
	styles.GrayscaleFast160x128DetailStyle,
	styles.GrayscaleFast160x128GraphStyle,
	styles.GrayscaleFast160x128MinimalStyle,
	styles.GrayscaleFast160x128CompactStyle,
	// 240x135 (main: overview)
	styles.GrayscaleFast240x135OverviewStyle,
	styles.GrayscaleFast240x135TimegraphStyle,
	styles.GrayscaleFast240x135DetailStyle,
	styles.GrayscaleFast240x135GraphStyle,
	styles.GrayscaleFast240x135MinimalStyle,
	styles.GrayscaleFast240x135CompactStyle,
	// 240x240 (main: overview)
	styles.GrayscaleFast240x240OverviewStyle,
	styles.GrayscaleFast240x240TimegraphStyle,
	styles.GrayscaleFast240x240DetailStyle,
	styles.GrayscaleFast240x240GraphStyle,
	styles.GrayscaleFast240x240MinimalStyle,
	// 240x320 (main: thermometer)
	styles.GrayscaleFast240x320ThermometerStyle,
	styles.GrayscaleFast240x320SparkStyle,
	styles.GrayscaleFast240x320HeatmapStyle,
	styles.GrayscaleFast240x320LEDsStyle,
	styles.GrayscaleFast240x320AvgThermoStyle,
	styles.GrayscaleFast240x320MinimalStyle,
	// 320x240 (main: overview)
	styles.GrayscaleFast320x240OverviewStyle,
	styles.GrayscaleFast320x240TimegraphStyle,
	styles.GrayscaleFast320x240DetailStyle,
	styles.GrayscaleFast320x240GraphStyle,
	styles.GrayscaleFast320x240MinimalStyle,
	// 320x480 (main: thermometer)
	styles.GrayscaleFast320x480ThermometerStyle,
	styles.GrayscaleFast320x480SparkStyle,
	styles.GrayscaleFast320x480HeatmapStyle,
	styles.GrayscaleFast320x480LEDsStyle,
	styles.GrayscaleFast320x480AvgThermoStyle,
	styles.GrayscaleFast320x480MinimalStyle,
	// 400x300 (main: overview)
	styles.GrayscaleFast400x300OverviewStyle,
	styles.GrayscaleFast400x300TimegraphStyle,
	styles.GrayscaleFast400x300DetailStyle,
	styles.GrayscaleFast400x300GraphStyle,
	styles.GrayscaleFast400x300MinimalStyle,
	// 480x320 (main: overview)
	styles.GrayscaleFast480x320OverviewStyle,
	styles.GrayscaleFast480x320TimegraphStyle,
	styles.GrayscaleFast480x320DetailStyle,
	styles.GrayscaleFast480x320GraphStyle,
	styles.GrayscaleFast480x320MinimalStyle,
	// 480x800 (main: thermometer)
	styles.GrayscaleFast480x800ThermometerStyle,
	styles.GrayscaleFast480x800SparkStyle,
	styles.GrayscaleFast480x800HeatmapStyle,
	styles.GrayscaleFast480x800LEDsStyle,
	styles.GrayscaleFast480x800AvgThermoStyle,
	styles.GrayscaleFast480x800MinimalStyle,
	// 800x480 (main: overview)
	styles.GrayscaleFast800x480OverviewStyle,
	styles.GrayscaleFast800x480TimegraphStyle,
	styles.GrayscaleFast800x480DetailStyle,
	styles.GrayscaleFast800x480GraphStyle,
	styles.GrayscaleFast800x480MinimalStyle,

	// ColorSlow
	// 32x128 (main: minimal)
	styles.ColorSlow32x128MinimalStyle,
	// 64x128 (main: thermometer)
	styles.ColorSlow64x128ThermometerStyle,
	styles.ColorSlow64x128SparkStyle,
	styles.ColorSlow64x128HeatmapStyle,
	styles.ColorSlow64x128LEDsStyle,
	styles.ColorSlow64x128AvgThermoStyle,
	styles.ColorSlow64x128MinimalStyle,
	// 80x160 (main: thermometer)
	styles.ColorSlow80x160ThermometerStyle,
	styles.ColorSlow80x160SparkStyle,
	styles.ColorSlow80x160HeatmapStyle,
	styles.ColorSlow80x160LEDsStyle,
	styles.ColorSlow80x160AvgThermoStyle,
	styles.ColorSlow80x160MinimalStyle,
	// 104x212 (main: thermometer)
	styles.ColorSlow104x212ThermometerStyle,
	styles.ColorSlow104x212SparkStyle,
	styles.ColorSlow104x212HeatmapStyle,
	styles.ColorSlow104x212LEDsStyle,
	styles.ColorSlow104x212AvgThermoStyle,
	styles.ColorSlow104x212MinimalStyle,
	// 122x250 (main: thermometer)
	styles.ColorSlow122x250ThermometerStyle,
	styles.ColorSlow122x250SparkStyle,
	styles.ColorSlow122x250HeatmapStyle,
	styles.ColorSlow122x250LEDsStyle,
	styles.ColorSlow122x250AvgThermoStyle,
	styles.ColorSlow122x250MinimalStyle,
	// 128x32 (main: minimal)
	styles.ColorSlow128x32MinimalStyle,
	styles.ColorSlow128x32CompactStyle,
	// 128x64 (main: overview)
	styles.ColorSlow128x64OverviewStyle,
	styles.ColorSlow128x64DetailStyle,
	styles.ColorSlow128x64GraphStyle,
	styles.ColorSlow128x64MinimalStyle,
	styles.ColorSlow128x64CompactStyle,
	// 128x128 (main: overview)
	styles.ColorSlow128x128OverviewStyle,
	styles.ColorSlow128x128DetailStyle,
	styles.ColorSlow128x128GraphStyle,
	styles.ColorSlow128x128MinimalStyle,
	styles.ColorSlow128x128CompactStyle,
	// 128x160 (main: thermometer)
	styles.ColorSlow128x160ThermometerStyle,
	styles.ColorSlow128x160SparkStyle,
	styles.ColorSlow128x160HeatmapStyle,
	styles.ColorSlow128x160LEDsStyle,
	styles.ColorSlow128x160AvgThermoStyle,
	styles.ColorSlow128x160MinimalStyle,
	styles.ColorSlow128x160CompactStyle,
	// 128x296 (main: thermometer)
	styles.ColorSlow128x296ThermometerStyle,
	styles.ColorSlow128x296SparkStyle,
	styles.ColorSlow128x296HeatmapStyle,
	styles.ColorSlow128x296LEDsStyle,
	styles.ColorSlow128x296AvgThermoStyle,
	styles.ColorSlow128x296MinimalStyle,
	styles.ColorSlow128x296CompactStyle,
	// 135x240 (main: thermometer)
	styles.ColorSlow135x240ThermometerStyle,
	styles.ColorSlow135x240SparkStyle,
	styles.ColorSlow135x240HeatmapStyle,
	styles.ColorSlow135x240LEDsStyle,
	styles.ColorSlow135x240AvgThermoStyle,
	styles.ColorSlow135x240MinimalStyle,
	styles.ColorSlow135x240CompactStyle,
	// 160x80 (main: overview)
	styles.ColorSlow160x80OverviewStyle,
	styles.ColorSlow160x80DetailStyle,
	styles.ColorSlow160x80GraphStyle,
	styles.ColorSlow160x80MinimalStyle,
	styles.ColorSlow160x80CompactStyle,
	// 160x128 (main: overview)
	styles.ColorSlow160x128OverviewStyle,
	styles.ColorSlow160x128DetailStyle,
	styles.ColorSlow160x128GraphStyle,
	styles.ColorSlow160x128MinimalStyle,
	styles.ColorSlow160x128CompactStyle,
	// 176x264 (main: thermometer)
	styles.ColorSlow176x264ThermometerStyle,
	styles.ColorSlow176x264SparkStyle,
	styles.ColorSlow176x264HeatmapStyle,
	styles.ColorSlow176x264LEDsStyle,
	styles.ColorSlow176x264AvgThermoStyle,
	styles.ColorSlow176x264MinimalStyle,
	styles.ColorSlow176x264CompactStyle,
	// 200x200 (main: overview)
	styles.ColorSlow200x200OverviewStyle,
	styles.ColorSlow200x200DetailStyle,
	styles.ColorSlow200x200GraphStyle,
	styles.ColorSlow200x200MinimalStyle,
	styles.ColorSlow200x200CompactStyle,
	// 212x104 (main: overview)
	styles.ColorSlow212x104OverviewStyle,
	styles.ColorSlow212x104DetailStyle,
	styles.ColorSlow212x104GraphStyle,
	styles.ColorSlow212x104MinimalStyle,
	styles.ColorSlow212x104CompactStyle,
	// 240x135 (main: overview)
	styles.ColorSlow240x135OverviewStyle,
	styles.ColorSlow240x135DetailStyle,
	styles.ColorSlow240x135GraphStyle,
	styles.ColorSlow240x135MinimalStyle,
	styles.ColorSlow240x135CompactStyle,
	// 240x240 (main: overview)
	styles.ColorSlow240x240OverviewStyle,
	styles.ColorSlow240x240DetailStyle,
	styles.ColorSlow240x240GraphStyle,
	styles.ColorSlow240x240MinimalStyle,
	// 240x320 (main: thermometer)
	styles.ColorSlow240x320ThermometerStyle,
	styles.ColorSlow240x320SparkStyle,
	styles.ColorSlow240x320HeatmapStyle,
	styles.ColorSlow240x320LEDsStyle,
	styles.ColorSlow240x320AvgThermoStyle,
	styles.ColorSlow240x320MinimalStyle,
	// 250x122 (main: overview)
	styles.ColorSlow250x122OverviewStyle,
	styles.ColorSlow250x122DetailStyle,
	styles.ColorSlow250x122GraphStyle,
	styles.ColorSlow250x122MinimalStyle,
	styles.ColorSlow250x122CompactStyle,
	// 264x176 (main: overview)
	styles.ColorSlow264x176OverviewStyle,
	styles.ColorSlow264x176DetailStyle,
	styles.ColorSlow264x176GraphStyle,
	styles.ColorSlow264x176MinimalStyle,
	styles.ColorSlow264x176CompactStyle,
	// 296x128 (main: overview)
	styles.ColorSlow296x128OverviewStyle,
	styles.ColorSlow296x128DetailStyle,
	styles.ColorSlow296x128GraphStyle,
	styles.ColorSlow296x128MinimalStyle,
	styles.ColorSlow296x128CompactStyle,
	// 300x400 (main: thermometer)
	styles.ColorSlow300x400ThermometerStyle,
	styles.ColorSlow300x400SparkStyle,
	styles.ColorSlow300x400HeatmapStyle,
	styles.ColorSlow300x400LEDsStyle,
	styles.ColorSlow300x400AvgThermoStyle,
	styles.ColorSlow300x400MinimalStyle,
	// 320x240 (main: overview)
	styles.ColorSlow320x240OverviewStyle,
	styles.ColorSlow320x240DetailStyle,
	styles.ColorSlow320x240GraphStyle,
	styles.ColorSlow320x240MinimalStyle,
	// 320x480 (main: thermometer)
	styles.ColorSlow320x480ThermometerStyle,
	styles.ColorSlow320x480SparkStyle,
	styles.ColorSlow320x480HeatmapStyle,
	styles.ColorSlow320x480LEDsStyle,
	styles.ColorSlow320x480AvgThermoStyle,
	styles.ColorSlow320x480MinimalStyle,
	// 400x300 (main: overview)
	styles.ColorSlow400x300OverviewStyle,
	styles.ColorSlow400x300DetailStyle,
	styles.ColorSlow400x300GraphStyle,
	styles.ColorSlow400x300MinimalStyle,
	// 480x320 (main: overview)
	styles.ColorSlow480x320OverviewStyle,
	styles.ColorSlow480x320DetailStyle,
	styles.ColorSlow480x320GraphStyle,
	styles.ColorSlow480x320MinimalStyle,
	// 480x800 (main: thermometer)
	styles.ColorSlow480x800ThermometerStyle,
	styles.ColorSlow480x800SparkStyle,
	styles.ColorSlow480x800HeatmapStyle,
	styles.ColorSlow480x800LEDsStyle,
	styles.ColorSlow480x800AvgThermoStyle,
	styles.ColorSlow480x800MinimalStyle,
	// 800x480 (main: overview)
	styles.ColorSlow800x480OverviewStyle,
	styles.ColorSlow800x480DetailStyle,
	styles.ColorSlow800x480GraphStyle,
	styles.ColorSlow800x480MinimalStyle,

	// ColorFast
	// 80x160 (main: thermometer)
	styles.ColorFast80x160ThermometerStyle,
	styles.ColorFast80x160SparkStyle,
	styles.ColorFast80x160HeatmapStyle,
	styles.ColorFast80x160LEDsStyle,
	styles.ColorFast80x160AvgThermoStyle,
	styles.ColorFast80x160MinimalStyle,
	// 128x128 (main: overview)
	styles.ColorFast128x128OverviewStyle,
	styles.ColorFast128x128TimegraphStyle,
	styles.ColorFast128x128DetailStyle,
	styles.ColorFast128x128GraphStyle,
	styles.ColorFast128x128MinimalStyle,
	styles.ColorFast128x128CompactStyle,
	// 128x160 (main: thermometer)
	styles.ColorFast128x160ThermometerStyle,
	styles.ColorFast128x160OverviewStyle,
	styles.ColorFast128x160SparkStyle,
	styles.ColorFast128x160HeatmapStyle,
	styles.ColorFast128x160LEDsStyle,
	styles.ColorFast128x160AvgThermoStyle,
	styles.ColorFast128x160MinimalStyle,
	styles.ColorFast128x160CompactStyle,
	// 135x240 (main: thermometer)
	styles.ColorFast135x240ThermometerStyle,
	styles.ColorFast135x240SparkStyle,
	styles.ColorFast135x240HeatmapStyle,
	styles.ColorFast135x240LEDsStyle,
	styles.ColorFast135x240AvgThermoStyle,
	styles.ColorFast135x240MinimalStyle,
	styles.ColorFast135x240CompactStyle,
	// 160x80 (main: overview)
	styles.ColorFast160x80OverviewStyle,
	styles.ColorFast160x80TimegraphStyle,
	styles.ColorFast160x80DetailStyle,
	styles.ColorFast160x80GraphStyle,
	styles.ColorFast160x80MinimalStyle,
	styles.ColorFast160x80CompactStyle,
	// 160x128 (main: overview)
	styles.ColorFast160x128OverviewStyle,
	styles.ColorFast160x128TimegraphStyle,
	styles.ColorFast160x128DetailStyle,
	styles.ColorFast160x128GraphStyle,
	styles.ColorFast160x128MinimalStyle,
	styles.ColorFast160x128CompactStyle,
	// 240x135 (main: overview)
	styles.ColorFast240x135OverviewStyle,
	styles.ColorFast240x135TimegraphStyle,
	styles.ColorFast240x135DetailStyle,
	styles.ColorFast240x135GraphStyle,
	styles.ColorFast240x135MinimalStyle,
	styles.ColorFast240x135CompactStyle,
	// 240x240 (main: overview)
	styles.ColorFast240x240OverviewStyle,
	styles.ColorFast240x240TimegraphStyle,
	styles.ColorFast240x240DetailStyle,
	styles.ColorFast240x240GraphStyle,
	styles.ColorFast240x240MinimalStyle,
	// 240x320 (main: thermometer)
	styles.ColorFast240x320ThermometerStyle,
	styles.ColorFast240x320OverviewStyle,
	styles.ColorFast240x320SparkStyle,
	styles.ColorFast240x320HeatmapStyle,
	styles.ColorFast240x320LEDsStyle,
	styles.ColorFast240x320AvgThermoStyle,
	styles.ColorFast240x320MinimalStyle,
	// 320x240 (main: overview)
	styles.ColorFast320x240OverviewStyle,
	styles.ColorFast320x240TimegraphStyle,
	styles.ColorFast320x240DetailStyle,
	styles.ColorFast320x240GraphStyle,
	styles.ColorFast320x240MinimalStyle,
	// 320x480 (main: thermometer)
	styles.ColorFast320x480ThermometerStyle,
	styles.ColorFast320x480SparkStyle,
	styles.ColorFast320x480HeatmapStyle,
	styles.ColorFast320x480LEDsStyle,
	styles.ColorFast320x480AvgThermoStyle,
	styles.ColorFast320x480MinimalStyle,
	// 480x320 (main: overview)
	styles.ColorFast480x320OverviewStyle,
	styles.ColorFast480x320TimegraphStyle,
	styles.ColorFast480x320DetailStyle,
	styles.ColorFast480x320GraphStyle,
	styles.ColorFast480x320MinimalStyle,
	// 480x800 (main: thermometer)
	styles.ColorFast480x800ThermometerStyle,
	styles.ColorFast480x800SparkStyle,
	styles.ColorFast480x800HeatmapStyle,
	styles.ColorFast480x800LEDsStyle,
	styles.ColorFast480x800AvgThermoStyle,
	styles.ColorFast480x800MinimalStyle,
	// 800x480 (main: overview)
	styles.ColorFast800x480OverviewStyle,
	styles.ColorFast800x480TimegraphStyle,
	styles.ColorFast800x480DetailStyle,
	styles.ColorFast800x480GraphStyle,
	styles.ColorFast800x480MinimalStyle,

	// Fans sub-style, on every capability and resolution. Registered after
	// every group's own variants, so it is reachable by name only and never
	// wins a fitness tie against a group's main variant.
	// 104x212
	styles.GrayscaleSlow104x212FansStyle,
	styles.ColorSlow104x212FansStyle,
	// 122x250
	styles.MonoSlow122x250FansStyle,
	styles.GrayscaleSlow122x250FansStyle,
	styles.ColorSlow122x250FansStyle,
	// 128x32
	styles.MonoSlow128x32FansStyle,
	styles.MonoFast128x32FansStyle,
	styles.GrayscaleSlow128x32FansStyle,
	styles.ColorSlow128x32FansStyle,
	// 128x64
	styles.MonoSlow128x64FansStyle,
	styles.MonoFast128x64FansStyle,
	styles.GrayscaleSlow128x64FansStyle,
	styles.GrayscaleFast128x64FansStyle,
	styles.ColorSlow128x64FansStyle,
	// 128x128
	styles.MonoSlow128x128FansStyle,
	styles.MonoFast128x128FansStyle,
	styles.GrayscaleSlow128x128FansStyle,
	styles.GrayscaleFast128x128FansStyle,
	styles.ColorSlow128x128FansStyle,
	styles.ColorFast128x128FansStyle,
	// 128x160
	styles.MonoSlow128x160FansStyle,
	styles.GrayscaleSlow128x160FansStyle,
	styles.GrayscaleFast128x160FansStyle,
	styles.ColorSlow128x160FansStyle,
	styles.ColorFast128x160FansStyle,
	// 128x296
	styles.GrayscaleSlow128x296FansStyle,
	styles.ColorSlow128x296FansStyle,
	// 135x240
	styles.MonoSlow135x240FansStyle,
	styles.GrayscaleSlow135x240FansStyle,
	styles.GrayscaleFast135x240FansStyle,
	styles.ColorSlow135x240FansStyle,
	styles.ColorFast135x240FansStyle,
	// 160x80
	styles.MonoSlow160x80FansStyle,
	styles.GrayscaleSlow160x80FansStyle,
	styles.GrayscaleFast160x80FansStyle,
	styles.ColorSlow160x80FansStyle,
	styles.ColorFast160x80FansStyle,
	// 160x128
	styles.MonoSlow160x128FansStyle,
	styles.GrayscaleSlow160x128FansStyle,
	styles.GrayscaleFast160x128FansStyle,
	styles.ColorSlow160x128FansStyle,
	styles.ColorFast160x128FansStyle,
	// 168x144
	styles.MonoFast168x144FansStyle,
	// 176x264
	styles.GrayscaleSlow176x264FansStyle,
	styles.ColorSlow176x264FansStyle,
	// 200x200
	styles.MonoSlow200x200FansStyle,
	styles.GrayscaleSlow200x200FansStyle,
	styles.ColorSlow200x200FansStyle,
	// 212x104
	styles.GrayscaleSlow212x104FansStyle,
	styles.ColorSlow212x104FansStyle,
	// 240x135
	styles.MonoSlow240x135FansStyle,
	styles.GrayscaleSlow240x135FansStyle,
	styles.GrayscaleFast240x135FansStyle,
	styles.ColorSlow240x135FansStyle,
	styles.ColorFast240x135FansStyle,
	// 240x240
	styles.MonoSlow240x240FansStyle,
	styles.GrayscaleSlow240x240FansStyle,
	styles.GrayscaleFast240x240FansStyle,
	styles.ColorSlow240x240FansStyle,
	styles.ColorFast240x240FansStyle,
	// 240x320
	styles.MonoSlow240x320FansStyle,
	styles.GrayscaleSlow240x320FansStyle,
	styles.GrayscaleFast240x320FansStyle,
	styles.ColorSlow240x320FansStyle,
	styles.ColorFast240x320FansStyle,
	// 250x122
	styles.MonoSlow250x122FansStyle,
	styles.GrayscaleSlow250x122FansStyle,
	styles.ColorSlow250x122FansStyle,
	// 264x176
	styles.GrayscaleSlow264x176FansStyle,
	styles.ColorSlow264x176FansStyle,
	// 296x128
	styles.GrayscaleSlow296x128FansStyle,
	styles.ColorSlow296x128FansStyle,
	// 300x400
	styles.GrayscaleSlow300x400FansStyle,
	styles.ColorSlow300x400FansStyle,
	// 320x240
	styles.MonoSlow320x240FansStyle,
	styles.GrayscaleSlow320x240FansStyle,
	styles.GrayscaleFast320x240FansStyle,
	styles.ColorSlow320x240FansStyle,
	styles.ColorFast320x240FansStyle,
	// 320x480
	styles.MonoSlow320x480FansStyle,
	styles.GrayscaleSlow320x480FansStyle,
	styles.GrayscaleFast320x480FansStyle,
	styles.ColorSlow320x480FansStyle,
	styles.ColorFast320x480FansStyle,
	// 32x128
	styles.MonoSlow32x128FansStyle,
	styles.MonoFast32x128FansStyle,
	styles.GrayscaleSlow32x128FansStyle,
	styles.ColorSlow32x128FansStyle,
	// 400x240
	styles.MonoFast400x240FansStyle,
	// 400x300
	styles.GrayscaleSlow400x300FansStyle,
	styles.GrayscaleFast400x300FansStyle,
	styles.ColorSlow400x300FansStyle,
	// 480x320
	styles.MonoSlow480x320FansStyle,
	styles.GrayscaleSlow480x320FansStyle,
	styles.GrayscaleFast480x320FansStyle,
	styles.ColorSlow480x320FansStyle,
	styles.ColorFast480x320FansStyle,
	// 480x800
	styles.GrayscaleSlow480x800FansStyle,
	styles.GrayscaleFast480x800FansStyle,
	styles.ColorSlow480x800FansStyle,
	styles.ColorFast480x800FansStyle,
	// 64x128
	styles.MonoSlow64x128FansStyle,
	styles.MonoFast64x128FansStyle,
	styles.GrayscaleSlow64x128FansStyle,
	styles.ColorSlow64x128FansStyle,
	// 800x480
	styles.MonoSlow800x480FansStyle,
	styles.GrayscaleSlow800x480FansStyle,
	styles.GrayscaleFast800x480FansStyle,
	styles.ColorSlow800x480FansStyle,
	styles.ColorFast800x480FansStyle,
	// 80x160
	styles.MonoSlow80x160FansStyle,
	styles.GrayscaleSlow80x160FansStyle,
	styles.GrayscaleFast80x160FansStyle,
	styles.ColorSlow80x160FansStyle,
	styles.ColorFast80x160FansStyle,
)
