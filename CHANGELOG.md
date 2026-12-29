# Changelog

## v0.1.2

- Replaced the hard-coded `\\.\DISPLAY1` target with active display-path enumeration.
- Added first-run monitor selection with a temporary visual identification marker.
- Persisted the selected monitor identity per user and re-prompted when it is unavailable.
- Added three dim, randomly positioned ambient particles on a pure-black background.
- Added slow particle movement, soft fade-in/fade-out, random respawn, and aspect-ratio-independent positioning.
- Limited animation updates to approximately 15 FPS while the overlay is visible.
- Updated documentation and added animation/display-structure tests.
