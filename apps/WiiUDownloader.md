---
layout: app

permalink: /WiiUDownloader/
description: "Cross-platform Wii U NUS downloader for Windows, macOS & Linux. No title keys needed. Alternative to Wii U USB Helper."
license: "GPL-3.0"

icons:
  - WiiUDownloader/icons/512x512/WiiUDownloader.png

screenshots:
  - WiiUDownloader/screenshot.png

authors:
  - name: "Xpl0itU"
    url: "https://github.com/Xpl0itU"

links:
  - type: GitHub
    url: Xpl0itU/WiiUDownloader
  - type: Download
    url: https://github.com/Xpl0itU/WiiUDownloader/releases

desktop:
  Desktop Entry:
    StartupWMClass: wiiudownloader.anylinux
    Name: WiiUDownloader
    Comment: Cross-platform Wii U NUS downloader for Windows, macOS & Linux. No title
      keys needed. Alternative to Wii U USB Helper.
    Exec: wiiudownloader
    Icon: WiiUDownloader
    Terminal: false
    Type: Application
    Categories: Network
    StartupNotify: true
    X-AppImage-Version: v3.3
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Xpl0itU|WiiUDownloader|latest|WiiUDownloader-Linux-x86_64.AppImage.zsync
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
