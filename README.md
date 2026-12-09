# kinetograph

<p align="center">
  <img src="docs/images/hero.gif" alt="Two gold pins drop into a drilled violet plate, and a blue ring rises off it, turns a full turn and settles back, and the pins lift out again, while the camera circles the parts" width="640">
</p>

An **animation layer** for Go: it moves [decad](https://github.com/lestrrat-3d/decad) bodies, a camera and
lights on a joint rig over time, and renders every frame to a numbered PNG with
[solidlens](https://github.com/lestrrat-3d/solidlens). It writes no video; ffmpeg or another video tool assembles
the PNGs.

> **Work in progress.** The API and supported capabilities may change.

## Why this exists

The first clip kinetograph produces is a landing-page video for decad: decad parts turning, sliding apart and
assembling, seen from a moving camera. Its program is the `clip` subcommand of the `_gallery` module in
[decad](https://github.com/lestrrat-3d/decad): `cd _gallery && go run . clip > assemble.sh && sh assemble.sh` in a
decad checkout renders it.

It also changes a body's shape over time. A parametric part rebuilds its decad body from parameters that change
with the frame, so a block can grow wider across a clip.

kinetograph is not a renderer, a video encoder, a physics engine or a CAD kernel. Rendering is solidlens's,
geometry is decad's, coordinate math is [r3](https://github.com/lestrrat-3d/r3)'s and quantities are
[units](https://github.com/lestrrat-3d/units)'s.

## What it does

Every motion below is a `Channel`: `units.Value` keyframes of one kind (an angle, a length, an opacity) with easing
between them. kinetograph renders each clip to PNG frames, and ffmpeg encodes them to a GIF.

| | |
|---|---|
| <img src="docs/images/features/revolute.gif" alt="A gold lid opens on its violet box about the box's top back edge and closes again" width="320"><br>**Revolute** joints turn a node about an axis through a centre point by an angle channel. | <img src="docs/images/features/prismatic.gif" alt="A gold carriage slides along a violet rail and back" width="320"><br>**Prismatic** joints slide a node along a direction by a length channel. |
| <img src="docs/images/features/orbit.gif" alt="A drilled plate with two pins and a ring stays still while the camera circles it once" width="320"><br>**Camera on the rig** attaches the camera to a node, so an orbit is a revolute joint about an axis through the camera's target. | <img src="docs/images/features/light.gif" alt="A light turns about the vertical axis and lights each side of the plate, pins and ring in turn" width="320"><br>**Node lights** attach to rig nodes like the camera, and `render.Style` gives each one a colour and an intensity channel. |
| <img src="docs/images/features/fade.gif" alt="A coral housing fades until a blue ring inside it shows, then fades back in" width="320"><br>**Fade** is a part's opacity channel; `render` mixes a fading part over whatever is behind it. | <img src="docs/images/features/reshape.gif" alt="A gold slab grows wider and taller, then shrinks back" width="320"><br>**Reshape** rebuilds a parametric part's decad body from channel values, once per distinct set of values. |

Regenerate every image on this page with `cd _gallery && go run . > assemble.sh && sh assemble.sh`.

## Usage

[`examples/kinetograph_sequence_example_test.go`](examples/kinetograph_sequence_example_test.go) renders a decad
block turning on one revolute joint while the camera orbits on another.
[`examples/kinetograph_reshape_example_test.go`](examples/kinetograph_reshape_example_test.go) renders a slab whose
width follows a channel. [`examples/kinetograph_appearance_example_test.go`](examples/kinetograph_appearance_example_test.go)
fades a block in while a point light circles it. [`examples/kinetograph_driven_example_test.go`](examples/kinetograph_driven_example_test.go)
poses a block from a caller's `TransformTrack`. [`examples/kinetograph_linkage_example_test.go`](examples/kinetograph_linkage_example_test.go)
films a two-link decad `Linkage` along its `Drive` with `Scene.AddLinkage`, each link posed by decad's
`Linkage.PoseAt`. [`examples/kinetograph_schedule_example_test.go`](examples/kinetograph_schedule_example_test.go)
films a crank-rocker, a linkage with a closed loop, with `Scene.AddSchedule` through one decad `Schedule`.
`go test ./examples/` runs all six and checks their output.

[`_clips/demo/`](_clips/demo/main.go) renders a 4.5 s demo clip: two pins drop into a drilled plate, and a ring
rises off it and turns half a turn while the camera orbits. `cd _clips/demo && go run . -out out` writes 108 frames
at 960x720 into `out/`.

Assemble the frames into a video with ffmpeg:

```
ffmpeg -framerate 24 -i frame_%06d.png -c:v libx264 -pix_fmt yuv420p clip.mp4
```

The `yuv420p` pixel format needs an even image width and height. kinetograph does not check this, because it is a
property of that codec.

A failing frame stops the sequence with a `*render.FrameError` that names the frame index and time. The same
inputs give byte-identical PNGs on one Go toolchain and architecture; the rules are in
[docs/design.md](docs/design.md) section 7.

## Layering

```
kinetograph/render   frames to solidlens scenes and PNG files   (imports solidlens)
  |
kinetograph          channels, rig, camera, lights, scene, clip  (this module)
  |
decad                3D bodies and Body.Tessellate               github.com/lestrrat-3d/decad
  |
r3                   vectors, rigid transforms                   github.com/lestrrat-3d/r3
  |
units                typed quantities (Value, Kind)              github.com/lestrrat-3d/units
```

The arrows point **down and never back up**. The root package imports decad, `r3` and `units`; `render` is the
only package that imports solidlens. None of them imports kinetograph.

[sketch](https://github.com/lestrrat-3d/sketch) builds the bodies in the tests, the examples and the `_clips` and
`_gallery` programs. No library package imports it.

## Design

[docs/design.md](docs/design.md) is the contract: the decisions, the public API, the error behaviour, the
determinism rules and the plan for later passes.

## License

This software, including its source code, is **source-available** and is licensed under the
[PolyForm Noncommercial License 1.0.0](LICENSE).

* **Noncommercial use is free.** Individuals, hobby and personal projects,
  research, education, nonprofits, and government may use, modify, and
  redistribute it at no cost, subject to the license terms.
* **Commercial / business use requires a separate license.** Any use by or for
  a business, including internal business use, or for commercial advantage,
  needs a separate commercial license from the copyright holder, unless the
  noncommercial license permits it.
* **A free copy grants no commercial permission.** Downloading, installing, or
  copying the software at no charge does not permit commercial use.
* **To obtain a commercial license,** contact the author on Bluesky
  at [@lestrrat.bsky.social](https://bsky.app/profile/lestrrat.bsky.social).

### Contributions

This repository does **not** accept external pull requests.
