---
layout: app

permalink: /rpv/
description: "Local anime video player in Rust and Vulkan"
license: "GPL-3.0-or-later"

icons:
  - rpv/icons/scalable/rpv.svg
screenshots:
- https://raw.githubusercontent.com/pedronalis/rpv/main/docs/readme/before-after.png

authors:
  - name: "pedronalis"
    url: "https://github.com/pedronalis"

links:
  - type: GitHub
    url: pedronalis/rpv
  - type: Download
    url: https://github.com/pedronalis/rpv/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: rpv
    Comment: Video player
    Exec: rpv %f
    Icon: rpv
    Terminal: false
    Categories: AudioVideo
    MimeType: video/x-matroska
    StartupNotify: false
    X-AppImage-Homepage: https://github.com/pedronalis/rpv
    X-AppImage-Name: rpv
    X-AppImage-Version: 0.2.1
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/pedronalis/rpv
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|pedronalis|rpv|latest|rpv-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: io.github.pedronalis.rpv
  Name:
    C: rpv
  Summary:
    C: Local anime video player in Rust and Vulkan
  Description:
    C: >-
      <p>rpv is a local desktop video player built in Rust and Vulkan without FFmpeg.
            It decodes video via Vulkan Video or native Rust software decoders, removes
            compression blocks, banding, and ringing from anime with in-house neural
            models while preserving native grain, and provides camera-aware frame
            interpolation alongside native ASS/SSA, SRT, WebVTT, PGS, and VobSub subtitles.</p>
  ProjectLicense: GPL-3.0-or-later
  Url:
    homepage: https://pedronalis.github.io/rpv/
    bugtracker: https://github.com/pedronalis/rpv/issues
  Launchable:
    desktop-id:
    - rpv.desktop
  Provides:
    binaries:
    - rpv
  Screenshots:
  - default: true
    caption:
      C: Before and after 1440p GPU anime restoration
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/pedronalis/rpv/main/docs/readme/before-after.png
      width: 1920
      height: 1260
      lang: C
  - caption:
      C: rpv start screen
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/pedronalis/rpv/main/docs/readme/home-en.png
      lang: C
  Releases:
  - version: 0.2.1
    unix-timestamp: 1797292800
  - version: 0.2.0
    unix-timestamp: 1797292800
  ContentRating:
    oars-1.1: {}
---
