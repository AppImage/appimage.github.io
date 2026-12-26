---
layout: app

permalink: /BaseCraft/
description: "Tables, queries, forms, reports and macros, in a single .basecraft file that is an ordinary SQLite database."
license: "AGPL-3.0"

icons:
  - BaseCraft/icons/1024x1024/basecraft.png

screenshots:
  - BaseCraft/screenshot.png

authors:
  - name: "gdsolutions-dev"
    url: "https://github.com/gdsolutions-dev"

links:
  - type: GitHub
    url: gdsolutions-dev/BaseCraft
  - type: Download
    url: https://github.com/gdsolutions-dev/BaseCraft/releases

desktop:
  Desktop Entry:
    Name: BaseCraft
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: basecraft
    StartupWMClass: BaseCraft
    X-AppImage-Version: 0.6.0
    Comment[fr]: Tables, requêtes, formulaires, états et macros, dans un seul fichier
      .basecraft qui est une base SQLite ordinaire.
    Keywords: database
    Comment: Tables, queries, forms, reports and macros, in a single .basecraft file
      that is an ordinary SQLite database.
    MimeType: application/x-basecraft
    Categories: Office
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"basecraft","version":"0.6.0","private":true,"description":"Desktop database application in the spirit of Microsoft Access","author":"SARL IN SET <info@in-set.com>","license":"AGPL-3.0-only","desktopName":"basecraft.desktop","homepage":"https://gdsolutions-dev.github.io/BaseCraft/","main":"out/main/index.js","dependencies":{"@codemirror/autocomplete":"6.20.4","@codemirror/lang-python":"6.2.1","@codemirror/language":"6.13.1","@codemirror/state":"6.7.6","@codemirror/view":"6.43.15","@fontsource-variable/inter":"5.3.0","@glideapps/glide-data-grid":"6.0.3","codemirror":"6.0.2","echarts":"6.1.0","i18next":"26.5.4","jszip":"3.10.2","lodash":"4.18.1","lucide-react":"1.61.0","marked":"4.3.0","mdb-reader":"3.2.0","pg":"8.23.1","react":"18.3.1","react-dom":"18.3.1","react-i18next":"17.1.0","react-responsive-carousel":"3.2.23","tedious":"20.3.8"}}
---
