---
layout: app

permalink: /Screen_Lens/
description: "Screen recorder with WebM video and animated GIF"

icons:
  - Screen_Lens/icons/256x256/sc-screen-lens.png

screenshots:
  - Screen_Lens/screenshot.png

authors:
  - name: "sc-software-tools"
    url: "https://github.com/sc-software-tools"

links:
  - type: GitHub
    url: sc-software-tools/sc-utility-suite-dist
  - type: Download
    url: https://github.com/sc-software-tools/sc-utility-suite-dist/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Screen Lens
    GenericName: Screen Recorder
    Comment: Screen recorder with WebM video and animated GIF
    Exec: sc-screen-lens %F
    Icon: sc-screen-lens
    Terminal: false
    Categories: AudioVideo
    StartupWMClass: ScreenLens.Desktop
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
---
