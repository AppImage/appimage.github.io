---
layout: app

permalink: /LayoutCraft/
description: "Draw diagrams and open Visio drawings"

icons:
  - LayoutCraft/icons/scalable/layoutcraft.svg

screenshots:
  - LayoutCraft/screenshot.png

authors:
  - name: "taron-sys"
    url: "https://github.com/taron-sys"

links:
  - type: GitHub
    url: taron-sys/LayoutCraft
  - type: Download
    url: https://github.com/taron-sys/LayoutCraft/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: LayoutCraft
    GenericName: Diagram editor
    Comment: Draw diagrams and open Visio drawings
    Exec: layoutcraft-app %f
    Icon: layoutcraft
    Terminal: false
    Categories: Graphics
    Keywords: diagram
    MimeType: application/vnd.ms-visio.drawing
    StartupWMClass: layoutcraft
    X-AppImage-Version: 0.1.5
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
    X-AppImage-Glibc-Required: GLIBC_2.35
---
