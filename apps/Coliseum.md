---
layout: app

permalink: /Coliseum/
description: "Coliseum runs chess engine tournaments, SPRT tests and Elo estimation in standard chess, Chess960 and the Lichess variants, and lets you play and train against engines."
license: "GPL-3.0"

icons:
  - Coliseum/icons/128x128/coliseum.png

screenshots:
  - Coliseum/screenshot.png

authors:
  - name: "PhelRin"
    url: "https://github.com/PhelRin"

links:
  - type: GitHub
    url: PhelRin/Coliseum
  - type: Download
    url: https://github.com/PhelRin/Coliseum/releases

desktop:
  Desktop Entry:
    Name: Coliseum
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: coliseum
    StartupWMClass: Coliseum
    X-AppImage-Version: 5.0.2
    Comment: Coliseum runs chess engine tournaments, SPRT tests and Elo estimation in
      standard chess, Chess960 and the Lichess variants, and lets you play and train
      against engines.
    Categories: Game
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
    X-AppImage-Glibc-Required: GLIBC_2.38
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"coliseum","version":"5.0.2","description":"Chess engine tournaments, testing and training, for standard chess, Chess960 and variants","main":"electron/main.js","author":"Rinarto Gibson","license":"GPL-3.0-or-later","dependencies":{"chess-opening-book-reader":"^0.1.0","chess.js":"^1.0.0-beta.8","clsx":"^2.1.0","electron-squirrel-startup":"^1.0.1","electron-store":"^11.0.2","electron-updater":"^6.8.9","framer-motion":"^11.0.3","glicko2":"^1.2.1","lucide-react":"^0.316.0","react":"^18.2.0","react-dom":"^18.2.0","recharts":"^3.7.0","tailwind-merge":"^2.2.1","tmi.js":"^1.8.5","tree-kill":"^1.2.2"}}
---
