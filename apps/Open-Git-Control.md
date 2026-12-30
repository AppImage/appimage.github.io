---
layout: app

permalink: /Open-Git-Control/
description: "Desktop app for organizing and controlling Git repositories."
license: "GPL-3.0"

icons:
  - Open-Git-Control/icons/3378x3378/open-git-control.png

screenshots:
  - Open-Git-Control/screenshot.png

authors:
  - name: "timbornemann"
    url: "https://github.com/timbornemann"

links:
  - type: GitHub
    url: timbornemann/Open-Git-Control
  - type: Download
    url: https://github.com/timbornemann/Open-Git-Control/releases

desktop:
  Desktop Entry:
    Name: Open-Git-Control
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: open-git-control
    StartupWMClass: Open-Git-Control
    X-AppImage-Version: 3.4.1
    Comment[de]: Desktop-Anwendung zum Organisieren und Verwalten von Git-Repositories.
    Comment[zh_CN]: 用于整理和管理 Git 仓库的桌面应用。
    Comment[es]: Aplicación de escritorio para organizar y gestionar repositorios Git.
    Comment: Desktop app for organizing and controlling Git repositories.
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"open-git-control","productName":"Open-Git-Control","desktopName":"Open-Git-Control","private":true,"version":"3.4.1","description":"Desktop app for organizing and controlling Git repositories.","license":"GPL-3.0-only","copyright":"Copyright © 2026 Tim Bornemann","author":{"name":"Tim Bornemann","email":"tim@timbornemann.de"},"main":"dist-electron/electron/main.js","repository":{"type":"git","url":"https://github.com/timbornemann/Open-Git-Control.git"},"dependencies":{"@codemirror/lang-cpp":"^6.0.3","@codemirror/lang-css":"^6.3.1","@codemirror/lang-go":"^6.0.1","@codemirror/lang-html":"^6.4.11","@codemirror/lang-java":"^6.0.2","@codemirror/lang-javascript":"^6.2.5","@codemirror/lang-json":"^6.0.2","@codemirror/lang-markdown":"^6.5.0","@codemirror/lang-python":"^6.2.1","@codemirror/lang-rust":"^6.0.2","@codemirror/lang-sql":"^6.10.0","@codemirror/lang-xml":"^6.1.0","@codemirror/lang-yaml":"^6.1.3","@codemirror/search":"^6.7.1","@tanstack/react-query":"^5.104.0","ajv":"^8.20.0","builder-util-runtime":"9.7.0","codemirror":"^6.0.2","d3-force":"^3.0.0","dompurify":"^3.4.17","electron-updater":"^6.8.9","html-minifier-terser":"^7.2.0","jsonc-parser":"^3.3.1","lucide-react":"^0.300.0","marked":"^18.0.5","octokit":"^5.0.5","react":"^18.2.0","react-dom":"^18.2.0","xml-formatter":"^3.7.0","yaml":"^2.9.0","zustand":"^5.0.14"},"overrides":{"brace-expansion@^5.0.0":"^5.0.12","@electron/get@3.1.0":{"global-agent":"^4.1.3"}}}
---
