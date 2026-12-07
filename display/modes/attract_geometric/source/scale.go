package source

// scaledProximityRadius returns the scaled CLUSTER_PROXIMITY_RADIUS value.
func scaledProximityRadius(sf float64) float64 {
	return ClusterProximityRadius * sf
}

// scaledFontSizeMin returns the scaled minimum font size for fragments.
func scaledFontSizeMin(sf float64) float64 {
	return 10 * sf
}

// scaledFontSizeMax returns the scaled maximum font size for fragments.
func scaledFontSizeMax(sf float64) float64 {
	return 16 * sf
}
