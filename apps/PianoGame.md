---
layout: app

permalink: /PianoGame/
description: "PianoGame desktop build (Electron, macOS/Linux/Windows)"

icons:
  - PianoGame/icons/128x128/pianogame-electron.png

screenshots:
  - PianoGame/screenshot.png

authors:
  - name: "manh9011"
    url: "https://github.com/manh9011"

links:
  - type: GitHub
    url: manh9011/PianoGame
  - type: Download
    url: https://github.com/manh9011/PianoGame/releases

desktop:
  Desktop Entry:
    Name: PianoGame
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pianogame-electron
    StartupWMClass: PianoGame
    X-AppImage-Version: 0.1.8
    Comment: PianoGame desktop build (Electron, macOS/Linux/Windows)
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

electron: {"name":"pianogame-electron","version":"0.1.8","private":true,"description":"PianoGame desktop build (Electron, macOS/Linux/Windows)","homepage":"https://github.com/manh9011/PianoGame","author":{"name":"Lương Xuân Mạnh","email":"manh9011@gmail.com"},"desktopName":"PianoGame","main":"main.cjs"}
---
