---
layout: app

permalink: /PGSketch/
description: "Edit a Postgres schema on a canvas and generate the migration SQL"
license: "MIT"

icons:
  - PGSketch/icons/128x128/pgsketch.png

screenshots:
  - PGSketch/screenshot.png

authors:
  - name: "PratikDev"
    url: "https://github.com/PratikDev"

links:
  - type: GitHub
    url: PratikDev/pgsketch
  - type: Download
    url: https://github.com/PratikDev/pgsketch/releases

desktop:
  Desktop Entry:
    Name: pgsketch
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pgsketch
    StartupWMClass: pgsketch
    X-AppImage-Version: 0.2.0
    Keywords: postgres
    Comment: Edit a Postgres schema on a canvas and generate the migration SQL
    Categories: Development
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

electron: {"name":"@pgsketch/desktop","version":"0.2.0","license":"MIT","description":"Edit a Postgres schema on a canvas and generate the migration SQL","homepage":"https://github.com/PratikDev/pgsketch","author":"Pratik Dev <pratikdevofficial1@gmail.com>","desktopName":"pgsketch.desktop","private":true,"main":"./out/main/index.js","dependencies":{"@codemirror/theme-one-dark":"^6.1.3","@electron-toolkit/utils":"^4.0.0","immer":"^11.2.14","pg":"8.23.1","pg-connection-string":"2.14.1","zod":"^4.6.7"}}
---
