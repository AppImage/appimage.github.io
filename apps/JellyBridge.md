---
layout: app

permalink: /JellyBridge/
description: "Watch your Jellyfin library in a native desktop app"
license: "GPL-3.0-or-later"

icons:
  - JellyBridge/icons/128x128/co.oddbench.JellyBridge.png
screenshots:
- https://raw.githubusercontent.com/oddbench-co/jellybridge/main/docs/screenshots/home.jpg

authors:

links:
  - type: Download
    url: https://raw.githubusercontent.com/oddbench-co/jellybridge/linux-packages/appimage/JellyBridge-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: JellyBridge
    GenericName: Jellyfin Client
    Comment: Watch your Jellyfin library in a native desktop app
    Exec: jellybridge
    Icon: co.oddbench.JellyBridge
    Terminal: false
    Categories: AudioVideo
    Keywords: jellyfin
    StartupWMClass: co.oddbench.JellyBridge
    X-AppImage-Version: 0.1.0
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://raw.githubusercontent.com/oddbench-co/jellybridge/linux-packages/appimage/JellyBridge-x86_64.AppImage.zsync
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
---
