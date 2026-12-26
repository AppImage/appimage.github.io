---
layout: app

permalink: /KChess-V2/
description: "Desktop chess: Stockfish, Lichess, puzzles and training"
license: "GPL-3.0"

icons:
  - KChess-V2/icons/512x512/kchess.png

screenshots:
  - KChess-V2/screenshot.png

authors:
  - name: "ketansingrole"
    url: "https://github.com/ketansingrole"

links:
  - type: GitHub
    url: ketansingrole/KChess-V2
  - type: Download
    url: https://github.com/ketansingrole/KChess-V2/releases

desktop:
  Desktop Entry:
    Name: KChess
    Exec: kchess %U
    Terminal: false
    Type: Application
    Icon: kchess
    StartupWMClass: kchess
    Comment: 'Desktop chess: Stockfish, Lichess, puzzles and training'
    Categories: Game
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
    X-AppImage-Payload-License: GPL-3.0
---
