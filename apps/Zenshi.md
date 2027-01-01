---
layout: app

permalink: /Zenshi/
description: "Zenshi clean-room Electron desktop workbench shell and renderer runtime"
license: "Apache-2.0"

icons:
  - Zenshi/icons/512x512/zenshi.png

screenshots:
  - Zenshi/screenshot.png

authors:
  - name: "Zenshi-dev"
    url: "https://github.com/Zenshi-dev"

links:
  - type: GitHub
    url: Zenshi-dev/zenshi
  - type: Download
    url: https://github.com/Zenshi-dev/zenshi/releases

desktop:
  Desktop Entry:
    Name: Zenshi
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: zenshi
    StartupWMClass: Zenshi
    X-AppImage-Version: 0.1.24
    Comment: Zenshi clean-room Electron desktop workbench shell and renderer runtime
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"@zenshi/desktop","version":"0.1.24","private":true,"description":"Zenshi clean-room Electron desktop workbench shell and renderer runtime","author":"koko <kokozenshii0308@gmail.com>","homepage":"https://github.com/Zenshi-dev/zenshi","license":"Apache-2.0","type":"module","main":"./out/main/index.js","types":"./dist/index.d.ts","exports":{".":{"@zenshi/source":"./src/index.ts","types":"./dist/index.d.ts","import":"./dist/index.js"}},"dependencies":{"@fontsource-variable/inter":"^6.0.2","@fontsource-variable/jetbrains-mono":"^6.0.2","lucide-react":"^0.511.0","react":"^19.1.0","react-dom":"^19.1.0"}}
---
