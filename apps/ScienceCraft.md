---
layout: app

permalink: /ScienceCraft/
description: "Install, update and launch science and engineering apps"
license: "MIT OR Apache-2.0"

icons:
  - ScienceCraft/icons/scalable/nl.opensourcecad.sciencecraft-launcher.svg

screenshots:
  - ScienceCraft/screenshot.png

authors:
  - name: "MisterMakerNL"
    url: "https://github.com/MisterMakerNL"

links:
  - type: GitHub
    url: MisterMakerNL/sciencecraft
  - type: Download
    url: https://github.com/MisterMakerNL/sciencecraft/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: ScienceCraft
    GenericName: App Launcher
    Comment: Install, update and launch science and engineering apps
    Exec: sciencecraft-launcher
    TryExec: sciencecraft-launcher
    Icon: nl.opensourcecad.sciencecraft-launcher
    Terminal: false
    StartupNotify: true
    StartupWMClass: nl.opensourcecad.sciencecraft-launcher
    Categories: Utility
    Keywords: craft
    X-AppImage-Version: 0.1.8
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|MisterMakerNL|sciencecraft|latest|sciencecraft-launcher-*-linux-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0
---
