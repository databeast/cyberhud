# Attract Modes

Attract modes are non-interactive ambient visual effects for a panel with nothing urgent to show. The daemon never switches to one on its own: you choose one with `cyberhudctl display set <region> <mode>`, step to one with the next and previous mode actions, or include it in a [cycle](cycle.md) rotation.

Each attract mode runs independently of system data feeds and requires no network connectivity or sensor input. They exist purely to keep the panel visually active, to give an OLED panel a changing image rather than static content, and to provide an ambient aesthetic when the device is unattended.

## Summary

| Mode ID | Title | Description |
|---------|-------|-------------|
| [attract_airlock](attract_airlock.md) | Airlock | An airlock cycle: the inner door seals, the pressure drops to nothing, then the outer door slides open on the stars |
| [attract_biohazard](attract_biohazard.md) | Biohazard | A containment-lab monitor: heartbeat trace, creeping gauges, an alarm, then a flatline |
| [attract_biometric](attract_biometric.md) | Biometric | A retinal scan that fails once with NO MATCH, then confirms the identity |
| [attract_bokeh](attract_bokeh.md) | Bokeh | Soft out-of-focus light circles drifting with gentle color variation |
| [attract_circuit](attract_circuit.md) | Circuit Growth | Copper traces grow across a circuit board, branching from seed pads, then pulses of light run out along them |
| [attract_cube](attract_cube.md) | Cube | A translucent cube tumbling in 3D |
| [attract_defrag](attract_defrag.md) | Defrag | A disk defragmenter: fragmented blocks hop into gaps, read and write cells flashing, until the disk is packed |
| [attract_dialup](attract_dialup.md) | Dial-Up | A modem handshake: dial tones, the screech on a scrolling spectrogram, and a stage log that ends in CONNECTED |
| [attract_dronehud](attract_dronehud.md) | Drone HUD | A night-vision drone view with a compass ribbon, ladders and a reticle locking onto a target |
| [attract_fireplace](attract_fireplace.md) | Fireplace | A roaring fire that builds, burns and dies back, with curling flames and a white-hot core |
| [attract_flythrough](attract_flythrough.md) | Fly-Through | A flight down a wireframe tunnel through firewall gates to a burst of light at the core |
| [attract_frontpanel](attract_frontpanel.md) | Front Panel | A mainframe operator console of counting LEDs and flipping switches that ends in HALT |
| [attract_geometric](attract_geometric.md) | Geometric | Rotating semi-transparent rectangles with sinusoidal fades and drifting pseudocode fragments |
| [attract_hexcrack](attract_hexcrack.md) | Hex Crack | A wall of churning hex with a password brute-forced out of it, ending in ACCESS GRANTED |
| [attract_icebreaker](attract_icebreaker.md) | ICE Breaker | A breaker program cracking layer after layer of hostile ICE until the core falls |
| [attract_imin](attract_imin.md) | I'm In | A wall of editor windows all typing at once, then one line left on screen |
| [attract_lake](attract_lake.md) | Lake Rain | Raindrops ripple a still lake, bending the neon sign reflections lying on its surface |
| [attract_matrix](attract_matrix.md) | Matrix | Animated matrix digital rain effect with scrolling columns of pseudorandom glyphs |
| [attract_neonstreet](attract_neonstreet.md) | Neon Street | Stuttering neon signs over a rain-slicked street, with reflections, ripples and a lone figure |
| [attract_netmap](attract_netmap.md) | Net Map | A network of nodes with a route traced hop by hop and the target going critical |
| [attract_orbital](attract_orbital.md) | Orbital | A satellite's ground track across a dotted world map, then a pass over a ground station and a lock |
| [attract_particles](attract_particles.md) | Particles | Drifting firefly-like particles with color cycling and edge-wrapping motion |
| [attract_plasma](attract_plasma.md) | Plasma | Lava-lamp plasma blob effect with smooth morphing color gradients and configurable spatial frequency |
| [attract_popsquares](attract_popsquares.md) | Pop Squares | A calm grid of color cells that gently pulse and fade — a supercomputer idling |
| [attract_popups](attract_popups.md) | Pop-ups | Alarm windows piling up faster than anyone could read them, then one giant ACCESS GRANTED |
| [attract_post](attract_post.md) | Boot POST | A BIOS power-on self test: memory counting up, a device roll call, a beep, then the loader starting the system |
| [attract_punchtape](attract_punchtape.md) | Punch Tape | A paper tape feeding past a lit read head while the message it encodes types out |
| [attract_reels](attract_reels.md) | Tape Deck | A tape deck with turning reels, a counter and a dancing level meter |
| [attract_seismograph](attract_seismograph.md) | Seismograph | A seismograph paper strip: a quiet trace, a P-wave tremor, then the S-wave hits and the magnitude settles |
| [attract_selfdestruct](attract_selfdestruct.md) | Self-Destruct | A self-destruct countdown: lockout, a reactor pulsing faster, the timer going red, and an abort at 00:01 |
| [attract_shapes](attract_shapes.md) | Shapes | Pulsing and rotating geometric shapes with configurable complexity and speed |
| [attract_skyline](attract_skyline.md) | Skyline | A neon city against a synthwave horizon, with a link resolving overhead |
| [attract_slogans](attract_slogans.md) | Slogans | Retro-futurist slogans over a synthwave horizon, with CRT, glitch and neon effects |
| [attract_sonar](attract_sonar.md) | Sonar | A sonar scope: a sweep arm with a fading wake lights contacts as it crosses them, then a target is locked |
| [attract_starfield](attract_starfield.md) | Starfield | Perspective depth starfield effect with stars emanating from a central vanishing point |
| [attract_terminal](attract_terminal.md) | Terminal | A green phosphor shell typing out an intrusion, line by line |
| [attract_waveform](attract_waveform.md) | Waveform | Oscilloscope-style animated waveform traces with phosphor persistence |
