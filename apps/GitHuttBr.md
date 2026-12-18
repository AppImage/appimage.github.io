---
layout: app

permalink: /GitHuttBr/
description: "A lightweight Git client built with Electron, React and clean architecture"
license: "Apache-2.0"

icons:
  - GitHuttBr/icons/1024x1024/githuttbr.png

screenshots:
  - GitHuttBr/screenshot.png

authors:
  - name: "StarleyDev"
    url: "https://github.com/StarleyDev"

links:
  - type: GitHub
    url: StarleyDev/githuttbr
  - type: Download
    url: https://github.com/StarleyDev/githuttbr/releases

desktop:
  Desktop Entry:
    Name: GitHuttBr
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: githuttbr
    StartupWMClass: githuttbr
    X-AppImage-Version: 4.96.0
    Comment: A lightweight Git client built with Electron, React and clean architecture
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
    X-AppImage-Glibc-Required: GLIBC_2.42
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"githuttbr","productName":"GitHuttBr","desktopName":"githuttbr.desktop","version":"4.96.0","description":"A lightweight Git client built with Electron, React and clean architecture","main":"out/main/index.js","engines":{"node":">=22.22.2"},"license":"Apache-2.0","homepage":"https://github.com/StarleyDev/githuttbr","author":{"name":"Starley - Mestre Jedi","email":"9012499+StarleyDev@users.noreply.github.com","url":"https://github.com/StarleyDev"},"dependencies":{"@simple-git/argv-parser":"3.0.0","electron-updater":"^6.8.11","js-yaml":"^5.5.0","jsonrepair":"^3.15.0","jszip":"^3.10.1","mammoth":"^1.12.0","marked":"^18.4.0","simple-git":"^4.1.0","web-tree-sitter":"^0.27.2","xlsx":"https://cdn.sheetjs.com/xlsx-0.20.3/xlsx-0.20.3.tgz"},"optionalDependencies":{"node-pty":"^1.0.0"}}
---
