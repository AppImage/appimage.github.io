---
layout: app

permalink: /py-svg2tikz/
description: "Convert SVG drawings into TikZ code for LaTeX, with a preview"
license: "GPL-3.0"

icons:
  - py-svg2tikz/icons/scalable/py-svg2tikz.svg

screenshots:
  - py-svg2tikz/screenshot.png

authors:
  - name: "nivaca"
    url: "https://github.com/nivaca"

links:
  - type: GitHub
    url: nivaca/py-svg2tikz
  - type: Download
    url: https://github.com/nivaca/py-svg2tikz/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: py-svg2tikz
    GenericName: SVG to TikZ converter
    GenericName[es]: Conversor de SVG a TikZ
    Comment: Convert SVG drawings into TikZ code for LaTeX, with a preview
    Comment[es]: Convertir dibujos SVG en código TikZ para LaTeX, con vista previa
    Keywords: SVG
    Keywords[es]: SVG
    Categories: Graphics
    Icon: py-svg2tikz
    Exec: py-svg2tikz-gui %f
    MimeType: image/svg+xml
    Terminal: false
    StartupNotify: true
    StartupWMClass: py-svg2tikz
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
