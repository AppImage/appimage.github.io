---
layout: app

permalink: /RoomCurve/
description: "Correzione acustica dell’audio del PC (livelli, ritardi, EQ, calibrazione automatica) con misure in più punti e curva X - Windows, Linux e macOS"
license: "GPL-3.0"

icons:
  - RoomCurve/icons/512x512/roomcurve.png

screenshots:
  - RoomCurve/screenshot.png

authors:
  - name: "orlandinialle12"
    url: "https://github.com/orlandinialle12"

links:
  - type: GitHub
    url: orlandinialle12/RoomCurve
  - type: Download
    url: https://github.com/orlandinialle12/RoomCurve/releases

desktop:
  Desktop Entry:
    Name: RoomCurve
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: roomcurve
    StartupWMClass: RoomCurve
    X-AppImage-Version: 3.8.4
    Comment: Correzione acustica dell’audio del PC (livelli, ritardi, EQ, calibrazione
      automatica) con misure in più punti e curva X - Windows, Linux e macOS
    Categories: Audio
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"roomcurve","productName":"RoomCurve","version":"3.8.4","description":"Correzione acustica dell'audio del PC (livelli, ritardi, EQ, calibrazione automatica) con misure in più punti e curva X - Windows, Linux e macOS","main":"main.js","author":{"name":"RoomCurve contributors","email":"363930293+orlandinialle12@users.noreply.github.com"},"license":"GPL-3.0-or-later","private":true,"homepage":"https://github.com/orlandinialle12/RoomCurve","repository":{"type":"git","url":"https://github.com/orlandinialle12/RoomCurve.git"}}
---
