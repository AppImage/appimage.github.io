---
layout: app

permalink: /steam-rom-manager/
description: "An app for managing ROMs in Steam"
license: "GPL-3.0"

icons:
  - steam-rom-manager/icons/256x256/steam-rom-manager.png

screenshots:
  - steam-rom-manager/screenshot.png

authors:
  - name: "FrogTheFrog"
    url: "https://github.com/FrogTheFrog"

links:
  - type: GitHub
    url: FrogTheFrog/steam-rom-manager
  - type: Download
    url: https://github.com/FrogTheFrog/steam-rom-manager/releases

desktop:
  Desktop Entry:
    Name: Steam ROM Manager
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: steam-rom-manager
    StartupWMClass: Steam ROM Manager
    X-AppImage-Version: 2.6.3
    Comment: An app for managing ROMs in Steam
    Categories: Utility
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

electron: {"name":"steam-rom-manager","version":"2.6.3","license":"GPL-3.0-or-later","description":"An app for managing ROMs in Steam","author":{"name":"cbartondock","url":"https://github.com/cbartondock","email":"cbartondock@gmail.com"},"main":"./dist/main.bundle.js","repository":{"type":"git","url":"https://github.com/SteamGridDB/steam-rom-manager"},"dependencies":{"@angular/animations":"^18.2.4","@angular/common":"^18.2.4","@angular/compiler":"^18.2.4","@angular/core":"^18.2.4","@angular/forms":"^18.2.4","@angular/platform-browser":"^18.2.4","@angular/platform-browser-dynamic":"^18.2.4","@angular/router":"^18.2.4","@jimp/wasm-webp":"^1.6.1","@node-steam/vdf":"https://github.com/cbartondock/vdf.git#tracklib","ajv":"^8.18.0","angular-draggable-droppable":"^8.0.0","async":"^3.2.6","bcp-47":"^2.1.0","binary-vdf-2":"^0.2.2","blizzard-product-parser":"https://github.com/cbartondock/blizzard-product-parser.git","chai":"^5.1.1","cli-color":"^2.0.4","colornames":"^1.1.1","copy-webpack-plugin":"^12.0.2","crc":"^4.3.2","detect-file-encoding-and-language":"^2.4.0","electron-log":"^5.2.0","electron-updater":"^6.3.4","electron-window-state":"^5.0.3","fast-memoize":"^2.5.2","fast-xml-parser":"^5.7.0","file-saver":"^2.0.5","file-uri-to-path":"^2.0.0","fs-extra":"^11.2.0","fuzzysort":"^3.1.0","glob":"^12.0.0","he":"^1.2.0","highlight.js":"^11.10.0","is-color":"^1.0.2","jimp":"^1.6.1","js-yaml":"^4.3.2","loader-utils":"^3.3.1","lodash":"^4.18.1","long":"^5.2.3","markdown-it":"^14.3.1","markdown-it-anchor":"^9.2.0","markdown-it-attrs":"^4.2.0","markdown-it-toc-done-right":"^4.2.0","mime-types":"^2.1.35","minimatch":"^10.0.1","ngx-color-picker":"^17.0.0","node-fetch":"^3.3.2","os-name":"^6.0.0","probe-image-size":"^7.2.3","rangy":"^1.3.1","reflect-metadata":"^0.2.2","rxjs":"^7.8.1","steam-shortcut-editor":"^3.1.3","steamgriddb":"^2.2.0","to-css":"^1.2.1","windows-shortcuts-ps":"https://github.com/cbartondock/windows-shortcuts-ps.git","winreg":"^1.2.5","xdg-parse":"^1.1.0","yaml":"^2.8.3","yargs":"^17.7.2","zone.js":"~0.14.10"}}
---
