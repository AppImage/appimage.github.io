---
layout: app

permalink: /RUNE/
description: "Rune: wardriving with Sigil boards, Flippers, SDRs and LoRa"
license: "MIT"

icons:
  - RUNE/icons/1024x1024/rune.png

screenshots:
  - RUNE/screenshot.png

authors:
  - name: "Baph0Mau5"
    url: "https://github.com/Baph0Mau5"

links:
  - type: GitHub
    url: Baph0Mau5/rune
  - type: Download
    url: https://github.com/Baph0Mau5/rune/releases

desktop:
  Desktop Entry:
    Name: Rune
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: rune
    StartupWMClass: Rune
    X-AppImage-Version: 1.3.5
    Keywords: wardrive
    Comment: 'Rune: wardriving with Sigil boards, Flippers, SDRs and LoRa'
    Categories: Network
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"rune-desktop","productName":"Rune","version":"1.3.5","description":"Rune: wardriving with Sigil boards, Flippers, SDRs and LoRa","main":"main.js","author":{"name":"Baph0Mau5","email":"316056130+Baph0Mau5@users.noreply.github.com"},"license":"MIT","allowScripts":{"electron@45.3.1":true},"dependencies":{"dbus-next":"^0.10.2"},"homepage":"https://github.com/Baph0Mau5/rune"}
---
