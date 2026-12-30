---
layout: app

permalink: /Steam_Guard_Desktop/
description: "Steam Guard authenticator for the desktop"
license: "MIT"

icons:
  - Steam_Guard_Desktop/icons/128x128/steamguard.png

screenshots:
  - Steam_Guard_Desktop/screenshot.png

authors:
  - name: "SunkwiBOT"
    url: "https://github.com/SunkwiBOT"

links:
  - type: GitHub
    url: SunkwiBOT/steam-guard-desktop
  - type: Download
    url: https://github.com/SunkwiBOT/steam-guard-desktop/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Steam Guard Desktop
    Comment: Steam Guard authenticator for the desktop
    Exec: steamguard
    Icon: steamguard
    Terminal: false
    Categories: Utility
    StartupWMClass: Steam Guard Desktop
    StartupNotify: true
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
    X-AppImage-Payload-License: MIT
---
