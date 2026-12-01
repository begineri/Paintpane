# Notice

Paintpane is a modified version of **Spice** (https://github.com/dixieflatline76/Spice).

- Original software: Copyright © 2026 Karl Kwong.
- Modifications: Copyright © 2026 begineri.

Both the original software and the modifications are licensed under the
PolyForm Noncommercial License 1.0.0, included in [LICENSE](LICENSE). That license
must accompany every copy of this software.

Paintpane is not made, endorsed or supported by Karl Kwong or the Spice project.
The names, logos and store listings of Spice belong to their owner; Paintpane uses
the Spice name only to identify where the code comes from.

The git history of the public repository (https://github.com/begineri/Paintpane) is
Spice's history up to the point where Paintpane branched off, followed by Paintpane's
changes as one commit per release. Everything in those Paintpane commits is a
modification of Spice by begineri.

## Third-party code

`pkg/wallpaper/internal/progjpeg` is a modified copy of the Go standard library's
`image/jpeg` package, Copyright 2009 The Go Authors, licensed under the BSD 3-Clause
License included in [pkg/wallpaper/internal/progjpeg/LICENSE](pkg/wallpaper/internal/progjpeg/LICENSE).
That notice also applies to the binaries built from this repository.

`third_party/fyne` is a copy of the **Fyne** GUI toolkit (https://fyne.io) v2.7.4 with a few
changes for Paintpane, each listed in [third_party/fyne/PAINTPANE.md](third_party/fyne/PAINTPANE.md).
Copyright (C) 2018 Fyne.io developers, licensed under the BSD 3-Clause License included in
[third_party/fyne/LICENSE](third_party/fyne/LICENSE). That notice also applies to the binaries
built from this repository.

## Museum images in the preview pages

The preview pages built into Paintpane (`asset/galleries/`) carry small, resized copies of museum
photographs. Most collections are public domain or CC0. Where a museum's licence asks for credit
(the National Palace Museum, ColBase, the National Museum of Norway), each page names the licence
at the end, and the Norwegian and Munich pages also credit every work under it.

The photographs of the **Bayerische Staatsgemäldesammlungen** (Bavarian State Painting
Collections, Munich), used in `asset/galleries/pinakothek/`, are licensed under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), © Bayerische
Staatsgemäldesammlungen. The resized thumbnails are adaptations of them and are offered under
CC BY-SA 4.0 as well; the PolyForm Noncommercial licence of Paintpane does not apply to them.

The museums do not endorse Paintpane.

## Fonts

Paintpane bundles a subset of **Noto Sans SC** (Regular and Bold), Copyright © 2014-2021 Adobe
(http://www.adobe.com/), licensed under the SIL Open Font License, Version 1.1. The licence is
included in [ui/fonts/OFL.txt](ui/fonts/OFL.txt). Noto is a trademark of Google Inc. Source and
subsetting: [assets-src/fonts/README.md](assets-src/fonts/README.md).
