---
layout: app

permalink: /featherplay/
description: "A light native player for YouTube Music"
license: "MIT"

icons:
  - featherplay/icons/scalable/dev.candygoogy.featherplay.svg
screenshots:
- https://raw.githubusercontent.com/candygoogy/featherplay/main/packaging/linux/screenshots/home-dark.png

authors:
  - name: "candygoogy"
    url: "https://github.com/candygoogy"

links:
  - type: GitHub
    url: candygoogy/featherplay
  - type: Download
    url: https://github.com/candygoogy/featherplay/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: featherplay
    GenericName: Music Player
    Comment: A light native player for YouTube Music
    Exec: featherplay %u
    Icon: dev.candygoogy.featherplay
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    MimeType: x-scheme-handler/featherplay
    StartupNotify: true
    StartupWMClass: dev.candygoogy.featherplay
    X-AppImage-Version: 0.14.2
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|candygoogy|featherplay|latest|featherplay-x86_64.AppImage.zsync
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
