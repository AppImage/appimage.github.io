---
layout: app

permalink: /GlassTube/
description: "Watch YouTube in a native KDE app"
license: "MIT"

icons:
  - GlassTube/icons/scalable/io.github.musabalbahry.GlassTube.svg

screenshots:
  - GlassTube/screenshot.png

authors:
  - name: "musabalbahry"
    url: "https://github.com/musabalbahry"

links:
  - type: GitHub
    url: musabalbahry/glasstube
  - type: Download
    url: https://github.com/musabalbahry/glasstube/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: GlassTube
    GenericName: YouTube Player
    Comment: Watch YouTube in a native KDE app
    Exec: glasstube %U
    Icon: io.github.musabalbahry.GlassTube
    Terminal: false
    Categories: AudioVideo
    MimeType: x-scheme-handler/glasstube
    StartupNotify: true
    StartupWMClass: glasstube
    Keywords: YouTube
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|musabalbahry|glasstube|latest|GlassTube-*-x86_64.AppImage.zsync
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
