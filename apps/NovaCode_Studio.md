---
layout: app

permalink: /NovaCode_Studio/
description: "Profesyonel Masaüstü ve Web Destekli Kod Editörü"
license: "MIT"

icons:
  - NovaCode_Studio/icons/512x512/novacode-studio.png

screenshots:
  - NovaCode_Studio/screenshot.png

authors:
  - name: "orayyilmaz16"
    url: "https://github.com/orayyilmaz16"

links:
  - type: GitHub
    url: orayyilmaz16/NovaCode-Studio
  - type: Download
    url: https://github.com/orayyilmaz16/NovaCode-Studio/releases

desktop:
  Desktop Entry:
    Name: NovaCode Studio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: novacode-studio
    StartupWMClass: NovaCode Studio
    X-AppImage-Version: 1.24.0
    Comment: Profesyonel Masaüstü ve Web Destekli Kod Editörü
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

electron: {"name":"novacode-studio","productName":"NovaCode Studio","version":"1.24.0","novaGithubClientId":"Ov23libmIBCtfaaE8qON","description":"Profesyonel Masaüstü ve Web Destekli Kod Editörü","license":"MIT","author":{"name":"Oray Yılmaz","email":"orayyilmaz16@gmail.com"},"main":"electron-main.cjs","dependencies":{"@lydell/node-pty":"^1.1.0","@monaco-editor/react":"^4.7.0","@tailwindcss/vite":"^4.3.5","@types/react":"^19.3.3","@types/react-dom":"^19.3.0","@xterm/addon-fit":"^0.11.0","@xterm/xterm":"^6.0.0","electron-is-dev":"^3.0.1","electron-updater":"6.8.11","lib0":"0.2.120","lucide-react":"^1.88.0","material-icon-theme":"^5.41.0","monaco-editor":"^0.58.0","prettier":"^3.10.2","react":"^19.3.1","react-dom":"^19.3.1","ssh2":"^1.17.0","tailwindcss":"^4.3.5","ws":"8.23.1","y-monaco":"0.1.6","y-protocols":"1.0.7","y-websocket":"3.1.0","yjs":"13.6.33"},"overrides":{"monaco-editor":{"dompurify":"^3.5.1"},"minimatch@^9":"11.0.10","minimatch@^10":"11.0.10","tar":"^8.0.5","@electron/asar":"^4.3.4","rimraf@~2.6.2":"^6.1.4"}}
---
