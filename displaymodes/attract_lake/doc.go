// Package attract_lake implements the "attract_lake" display mode: rain falling
// on a lake at night. Each drop sends out a ring, and the rings bend the neon
// sign reflections lying on the water.
//
// The picture is two layers of one idea, the water's surface slope:
//
//   - Every drop alive at the moment adds a ring, a cosine wave under a
//     Gaussian envelope that spreads, widens and weakens, to a field of surface
//     height and slope.
//   - A colour panel reflects a night scene of neon signs (round glows, tall
//     smeared streaks and wide bars, in magenta, violet, orange, pink and
//     amber) and draws each pixel from where the slope sends the eye, so the
//     signs bend and shimmer around each ring. Crests catch a pale glint and a
//     fresh splash flashes.
//   - Every other panel has no reflection to bend, so it shows the rings
//     alone: bright crests on black, by height on a grayscale panel and lit or
//     not on a 1-bit one.
//
// It is an attractkit mode (see displaymodes/attractkit):
//
//   - source/ declares the mode's knob (intensity) as a policykit key and
//     schedules the rain: when and where each drop lands, as a pure function
//     of time and seed.
//   - scene/ draws the lake as a pure function of the scene's time T and seed.
//   - policy.go registers the mode with kit.NewMode: continuous play, every
//     kit effect off by default.
//   - styles/ holds one file per resolution, each style calling the shared
//     stageBuild engine; registry.go lists them in order.
//
// A slow panel shows the lake at one fixed moment of the rain.
package attract_lake
