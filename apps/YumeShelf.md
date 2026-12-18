---
layout: app

permalink: /YumeShelf/
description: "YumeShelf Game Library Launcher"
license: "MIT"

icons:
  - YumeShelf/icons/4096x4096/yumeshelf.png

screenshots:
  - YumeShelf/screenshot.png

authors:
  - name: "loerei"
    url: "https://github.com/loerei"

links:
  - type: GitHub
    url: loerei/YumeShelf
  - type: Download
    url: https://github.com/loerei/YumeShelf/releases

desktop:
  Desktop Entry:
    Name: YumeShelf
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: yumeshelf
    StartupWMClass: YumeShelf
    X-AppImage-Version: 2.6.0
    Comment: YumeShelf Game Library Launcher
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MIT

electron: {"name":"yumeshelf","version":"2.6.0","author":"loerei","description":"YumeShelf Game Library Launcher","main":"dist/main.js","engines":{"node":">=22.0.0"},"packageManager":"pnpm@10.6.2","dependencies":{"@dnd-kit/core":"^6.3.1","@dnd-kit/sortable":"^10.0.0","@dnd-kit/utilities":"^3.2.2","@tanstack/react-virtual":"^3.14.26","@yumeshelf/engine":"workspace:*","argparse":"^2.0.1","builder-util-runtime":"^9.2.9","debug":"^4.4.0","dotenv":"^17.4.2","electron-updater":"^6.8.3","extract-file-icon":"^0.3.2","fs-extra":"^10.1.0","graceful-fs":"^4.2.11","js-yaml":"^5.2.1","jsonfile":"^6.2.1","lazy-val":"^1.0.5","lodash.escaperegexp":"^4.1.2","lodash.isequal":"^4.5.0","ms":"^2.1.3","react":"^19.3.1","react-dom":"^19.3.1","sax":"^1.4.1","semver":"^7.7.4","tiny-typed-emitter":"^2.1.0","universalify":"^2.0.1","use-sync-external-store":"^1.7.0"}}
---
