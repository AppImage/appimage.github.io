---
layout: app

permalink: /Stremio_Enhanced/
description: "Electron-based Stremio client with plugins and themes support."
license: "MIT"

icons:
  - Stremio_Enhanced/icons/512x512/stremio-enhanced.png

screenshots:
  - Stremio_Enhanced/screenshot.png

authors:
  - name: "REVENGE977"
    url: "https://github.com/REVENGE977"

links:
  - type: GitHub
    url: REVENGE977/stremio-enhanced
  - type: Download
    url: https://github.com/REVENGE977/stremio-enhanced/releases

desktop:
  Desktop Entry:
    Name: Stremio Enhanced
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: stremio-enhanced
    StartupWMClass: stremio-enhanced
    X-AppImage-Version: 1.3.2
    Comment: Electron-based Stremio client with plugins and themes support.
    Categories: AudioVideo
    MimeType: x-scheme-handler/stremio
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
    X-AppImage-Payload-License: MIT

electron: {"name":"stremio-enhanced","version":"1.3.2","description":"Electron-based Stremio client with plugins and themes support.","main":"./dist/main.js","repository":"https://github.com/REVENGE977/stremio-enhanced.git","publish":{"provider":"github","releaseType":"release"},"author":"REVENGE","license":"MIT","dependencies":{"@kmamal/sdl":"^0.11.13","@xhayper/discord-rpc":"^1.3.0","discord-api-types":"^0.37.119","electron-libmpv":"github:REVENGE977/electron-libmpv","marked":"^15.0.7","p-limit":"^7.2.0","unzipper":"^0.12.3","winston":"^3.11.0"},"overrides":{"node-gyp":"^12.1.0","node-abi":"^4.43.0"},"optionalDependencies":{"dmg-license":"^1.0.11"},"files":["static/**/*","!**/node_modules/*","!**/dist/*","!**/src/*","index.html"],"allowScripts":{"electron@41.1.0":true,"electron-winstaller@5.4.0":true,"github:REVENGE977/electron-libmpv#7397ab16a991cb0b88394f72c417edaa0aee8df4":true,"github:REVENGE977/electron-libmpv#c86035bbd9252bd0f98e079bf372bbd16ccf3262":true,"@kmamal/sdl@0.11.13":true}}
---
