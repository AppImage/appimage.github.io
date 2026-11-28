---
layout: app

permalink: /Frame/
description: "Convert video, audio, image, subtitle, and metadata settings with FFmpeg."
license: "GPL-3.0"

icons:
  - Frame/icons/128x128/frame.png

screenshots:
  - Frame/screenshot.png

authors:
  - name: "66HEX"
    url: "https://github.com/66HEX"

links:
  - type: GitHub
    url: 66HEX/frame
  - type: Download
    url: https://github.com/66HEX/frame/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: Frame
    GenericName: Media Converter
    Comment: Convert video, audio, image, subtitle, and metadata settings with FFmpeg.
    TryExec: AppRun
    StartupNotify: true
    Exec: AppRun
    Icon: frame
    Categories: AudioVideo
    Keywords: frame
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|66HEX|frame|latest|Frame-x86_64.AppImage.zsync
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
