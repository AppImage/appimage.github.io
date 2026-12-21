---
layout: app

permalink: /long-screenshot-desktop/
description: "Scrolling Screen Capture & Stitcher"
license: "MIT"

icons:
  - long-screenshot-desktop/icons/128x128/longscreenshot.png

screenshots:
  - long-screenshot-desktop/screenshot.png

authors:
  - name: "nabeghe"
    url: "https://github.com/nabeghe"

links:
  - type: GitHub
    url: nabeghe/long-screenshot-desktop
  - type: Download
    url: https://github.com/nabeghe/long-screenshot-desktop/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: LongScreenshot
    Comment: Scrolling Screen Capture & Stitcher
    Exec: longscreenshot
    Icon: longscreenshot
    Terminal: false
    Categories: Utility
    X-AppImage-Homepage: https://github.com/nabeghe/long-screenshot-desktop
    X-AppImage-Name: LongScreenshot
    X-AppImage-Version: 1.1.2
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/nabeghe/long-screenshot-desktop
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|nabeghe|long-screenshot-desktop|latest|LongScreenshot-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT
---
