---
layout: app

permalink: /Stremio_Premium/
description: "Desktop Stremio client with built-in mpv playback, skip intro, media info and profiles. Unofficial; not affiliated with Stremio."
license: "MIT"

icons:
  - Stremio_Premium/icons/512x512/stremio-premium.png

screenshots:
  - Stremio_Premium/screenshot.png

authors:
  - name: "tr33k"
    url: "https://github.com/tr33k"

links:
  - type: GitHub
    url: tr33k/stremio-premium
  - type: Download
    url: https://github.com/tr33k/stremio-premium/releases

desktop:
  Desktop Entry:
    Name: Stremio Premium
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: stremio-premium
    StartupWMClass: stremio-premium
    X-AppImage-Version: 1.0.0
    Comment: Desktop Stremio client with built-in mpv playback, skip intro, media info
      and profiles. Unofficial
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

electron: {"name":"stremio-premium","version":"1.0.0","description":"Stremio Premium: a desktop Stremio client with skip intro, player info, maturity ratings, kids profiles, plugins and themes.","main":"./dist/main.js","repository":"https://github.com/tr33k/stremio-premium.git","publish":{"provider":"github","releaseType":"release"},"author":"tr33k","license":"MIT","dependencies":{"@kmamal/sdl":"^0.11.13","@xhayper/discord-rpc":"^1.3.0","discord-api-types":"^0.37.119","electron-libmpv":"github:REVENGE977/electron-libmpv","marked":"^15.0.7","p-limit":"^7.2.0","unzipper":"^0.12.3","winston":"^3.11.0"},"overrides":{"node-gyp":"^12.1.0","node-abi":"^4.43.0"},"optionalDependencies":{"dmg-license":"^1.0.11"},"files":["static/**/*","!**/node_modules/*","!**/dist/*","!**/src/*","index.html"],"allowScripts":{"electron@41.1.0":true,"electron-winstaller@5.4.0":true,"github:REVENGE977/electron-libmpv#7397ab16a991cb0b88394f72c417edaa0aee8df4":true,"github:REVENGE977/electron-libmpv#c86035bbd9252bd0f98e079bf372bbd16ccf3262":true,"@kmamal/sdl@0.11.13":true}}
---
