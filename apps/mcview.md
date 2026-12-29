---
layout: app

permalink: /mcview/
description: "Fast 2D/isometric Minecraft world map viewer"
license: "GPL-3.0-or-later"

icons:
  - mcview/icons/scalable/io.github.kbinani.mcview.svg
screenshots:
- https://raw.githubusercontent.com/chrisalexdev/mcview/refs/heads/base/image/store/flathub/b0whvxd.png

authors:
  - name: "chrisalexdev"
    url: "https://github.com/chrisalexdev"

links:
  - type: GitHub
    url: chrisalexdev/mcview
  - type: Download
    url: https://github.com/chrisalexdev/mcview/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: mcview
    GenericName: Minecraft World Viewer
    Comment: Fast 2D/isometric Minecraft world map viewer
    Exec: mcview %f
    Icon: io.github.kbinani.mcview
    Terminal: false
    Categories: Graphics
    Keywords: Minecraft
    StartupNotify: true
    X-SingleMainWindow: true
    X-AppImage-Version: 4.3.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|chrisalexdev|mcview|latest|mcview-*x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0
---
