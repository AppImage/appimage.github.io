---
layout: app

permalink: /Portablr/
description: "Browse, download and manage AppImages"
license: "GPL-3.0-or-later"

icons:
  - Portablr/icons/scalable/io.github.balthier82.Portablr.svg
screenshots:
- https://raw.githubusercontent.com/balthier82/portablr/main/docs/screenshots/explore.png

authors:
  - name: "balthier82"
    url: "https://github.com/balthier82"

links:
  - type: GitHub
    url: balthier82/portablr
  - type: Download
    url: https://github.com/balthier82/portablr/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Portablr
    GenericName: AppImage Store
    Comment: Browse, download and manage AppImages
    Exec: portablr
    Icon: io.github.balthier82.Portablr
    Terminal: false
    Categories: GTK
    Keywords: AppImage
    StartupNotify: true
    StartupWMClass: io.github.balthier82.Portablr
    X-AppImage-Name: Portablr
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|balthier82|portablr|latest|Portablr-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
