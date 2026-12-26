---
layout: app

permalink: /PPSSPP/
description: "A PlayStation Portable emulator"

icons:
  - PPSSPP/icons/256x256/ppsspp.png

screenshots:
  - PPSSPP/screenshot.png

authors:
  - name: "hrydgard"
    url: "https://github.com/hrydgard"

links:
  - type: GitHub
    url: hrydgard/ppsspp
  - type: Download
    url: https://github.com/hrydgard/ppsspp/releases

desktop:
  Desktop Entry:
    Name: PPSSPP
    Exec: PPSSPPSDL
    Comment: A PlayStation Portable emulator
    Icon: ppsspp
    Type: Application
    Keywords: Sony
    Categories: Game
    MimeType: application/x-cd-image
    StartupWMClass: org.ppsspp.PPSSPP
    X-AppImage-Name: PPSSPP
    X-AppImage-Version: v2.0
    X-AppImage-Arch: x86_64
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|hrydgard|ppsspp|latest|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
---
