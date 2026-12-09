<!-- markdownlint-disable MD033 MD041 -->
<!-- docs/README.zh-CN.md mirrors this file block for block; change both together. -->
<p align="center"><b>English</b> | <a href="docs/README.zh-CN.md">简体中文</a></p>

<p align="center"><img src="site/assets/icon-256.png" width="96" height="96" alt="Paintpane"></p>

<h1 align="center">Paintpane</h1>

<p align="center">Museum masterpieces on your desktop.</p>

<p align="center"><a href="https://apps.microsoft.com/detail/9PM9S0JCPJTX?referrer=appbadge&amp;mode=full"><picture><source media="(prefers-color-scheme: dark)" srcset="https://get.microsoft.com/images/en-us%20light.svg"><img src="https://get.microsoft.com/images/en-us%20dark.svg" width="200" alt="Download from the Microsoft Store"></picture></a></p>

<p align="center"><a href="https://github.com/begineri/Paintpane/releases/latest"><img src="https://img.shields.io/github/v/release/begineri/Paintpane?label=release&amp;color=blue" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-lightgrey" alt="License: PolyForm Noncommercial 1.0.0"></a>
  <a href="https://begineri.github.io/Paintpane/privacy.html"><img src="https://img.shields.io/badge/telemetry-none-brightgreen" alt="Telemetry: none"></a></p>

<p align="center">Or download <a href="https://github.com/begineri/Paintpane/releases/latest/download/paintpane.exe"><b>paintpane.exe</b></a> directly (portable, no installer) · <a href="https://begineri.github.io/Paintpane/">Website</a></p>

<p align="center"><img src="site/assets/img/s1-desktop.jpg" width="720" alt="A Windows desktop showing Renoir’s Two Sisters (On the Terrace) whole"><br><sub>Two Sisters (On the Terrace) — Pierre-Auguste Renoir · Art Institute of Chicago</sub></p>

Paintpane is a free wallpaper app for Windows 10 and 11. It sets paintings from museums' open-access collections as your desktop wallpaper and changes to a new one on a schedule. You choose how each one is shown: Full artwork, Museum frame or Smart crop.

- **Lives in the tray, changes on a schedule.** Works come from the open-access collections of The Metropolitan Museum of Art, the Art Institute of Chicago, the Cleveland Museum of Art, the Rijksmuseum, the National Palace Museum, Statens Museum for Kunst, the J. Paul Getty Museum, the National Gallery of Art, the Yale University Art Collections, Paris Musées, the Finnish National Gallery, the Smithsonian National Museum of Asian Art, the National Museums of Japan (ColBase), the National Museum of Norway, the Los Angeles County Museum of Art and the Bavarian State Painting Collections in Munich. The first line of the tray menu names the work, the artist and the museum.
- **Three display modes, Full artwork by default.** Full artwork fits the entire painting on your screen, Museum frame puts it in a frame, and Smart crop fills the screen and cuts off the edges. Nothing is drawn over the picture.
- **Or use your own pictures.** Pictures from the wallpaper site wallhaven, the free photo library Pexels or Wikipedia's media library Wikimedia Commons, or a folder on your PC.

**Download:** `paintpane.exe` from [Releases](https://github.com/begineri/Paintpane/releases/latest).

Unofficial fork of [Spice](https://github.com/dixieflatline76/Spice) by Karl Kwong · PolyForm Noncommercial License 1.0.0

## What it does

Paintpane cycles wallpapers from open-access museum collections (The Metropolitan Museum of Art, the Art Institute of Chicago, the Cleveland Museum of Art, the Rijksmuseum, the National Palace Museum, Statens Museum for Kunst, the J. Paul Getty Museum, the National Gallery of Art, the Yale University Art Collections, Paris Musées, the Finnish National Gallery, the Smithsonian National Museum of Asian Art, the National Museums of Japan, the National Museum of Norway, the Los Angeles County Museum of Art, the Bavarian State Painting Collections), Wikimedia Commons, wallhaven, Pexels, local folders and your favorites. A new installation starts with only the museum collections and Favorites turned on; the other sources are off until you turn them on in Settings › Sources. It runs in the Windows system tray and supports global hotkeys. It handles each monitor independently. All of that comes from Spice; see [What's different from Spice](#whats-different-from-spice) for what Paintpane adds.

## Download

Get `paintpane.exe` from the [latest release](https://github.com/begineri/Paintpane/releases/latest). It is a single portable file: no installer needed.

Or get Paintpane from the [Microsoft Store](https://apps.microsoft.com/detail/9PM9S0JCPJTX): the Store installs and updates it, and its settings are kept apart from the portable exe.

- **Windows 10 / 11, 64-bit.** macOS builds are not provided.
- **Windows SmartScreen warning:** the build is not code-signed, so Windows may say it "protected your PC". Choose **More info → Run anyway**. You can check the file against the SHA-256 published with each release.
- **Settings are separate from Spice.** Paintpane keeps its own settings and cache, so it will not touch an installed copy of Spice. Do not run both at the same time: both would change your wallpaper.

## What's different from Spice

- **Full artwork by default**: the whole painting on the screen, with or without a museum frame. Spice's cropping stays as **Smart crop**, and **Tune image** adjusts a single picture.
- **Nine more museums:** the National Gallery of Art, the Yale University Art Collections, Paris Musées, the Finnish National Gallery, the Smithsonian National Museum of Asian Art, the National Museums of Japan, the National Museum of Norway, the Los Angeles County Museum of Art and the Bavarian State Painting Collections, 16 in all.
- **NSFW images are hidden by default.**
- **The Windows lock screen gets a painting too.**
- **Redesigned and quieter.** New settings window and tray menu, starts with Windows, no notifications, less disk and memory use.
- **No browser extension.** The Chrome and Firefox extensions belong to the Spice project and are not tested with Paintpane.

## Build from source

Requires Go 1.27 (the version CI and release builds use) and a MinGW-w64 C compiler (for Fyne/OpenGL).

```bash
go test ./...
go build -tags release -o bin/paintpane.exe -ldflags "-s -w -H=windowsgui -X main.version=$(cat version.txt)" ./cmd/spice
```

The Go module path is still `github.com/dixieflatline76/Spice/v2`, kept on purpose so the code stays easy to compare with Spice.

The Fyne GUI toolkit is built from a patched copy in [`third_party/fyne`](third_party/fyne/) (Fyne 2.7.4; `go.mod` points to it with a `replace`). Its [PAINTPANE.md](third_party/fyne/PAINTPANE.md) lists every change.

The website is plain HTML and CSS in [`site/`](site/); open `site/index.html` in a browser to preview it.

## Contributing

Ideas and bug reports are welcome in [Issues](https://github.com/begineri/Paintpane/issues). Please report Paintpane problems here, not to the Spice project. If you would like to contribute code, see [CONTRIBUTING.md](.github/CONTRIBUTING.md).

## Credits

Paintpane is built on [Spice](https://github.com/dixieflatline76/Spice), created by Karl Kwong. Nearly all of the application is his work. Paintpane was called MuseWall while it was in development. Artwork comes from the open-access programmes of the museums listed above.

## License

Paintpane is distributed under the same [PolyForm Noncommercial License 1.0.0](LICENSE) as Spice, with Karl Kwong's copyright notice kept. **Noncommercial use only**: you may use, study, modify and share it, but not for commercial advantage or monetary compensation. See [NOTICE.md](NOTICE.md).

Third-party code in this repository keeps its own licence: the patched Fyne in [`third_party/fyne`](third_party/fyne/) and the JPEG decoder in [`pkg/wallpaper/internal/progjpeg`](pkg/wallpaper/internal/progjpeg/) are under the BSD 3-Clause License (see NOTICE.md).
