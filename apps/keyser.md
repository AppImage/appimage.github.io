---
layout: app

permalink: /keyser/
description: "Keyser as a desktop app: chats, files, terminals and a browser side by side"
license: "MIT"

icons:
  - keyser/icons/1024x1024/keyser-desktop.png

screenshots:
  - keyser/screenshot.png

authors:
  - name: "el-noir"
    url: "https://github.com/el-noir"

links:
  - type: GitHub
    url: el-noir/keyser
  - type: Download
    url: https://github.com/el-noir/keyser/releases

desktop:
  Desktop Entry:
    Name: Keyser
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: keyser-desktop
    StartupWMClass: keyser-desktop
    X-AppImage-Version: 0.6.0
    Comment: 'Keyser as a desktop app: chats, files, terminals and a browser side by
      side'
    Categories: Development
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

electron: {"name":"keyser-desktop","productName":"Keyser","version":"0.6.0","description":"Keyser as a desktop app: chats, files, terminals and a browser side by side","homepage":"https://github.com/el-noir/keyser","author":"Mudasir Shah <158773987+el-noir@users.noreply.github.com>","private":true,"license":"MIT","type":"module","main":"out/main/index.js","desktopName":"keyser-desktop.desktop","trustedDependencies":["electron","esbuild"],"dependencies":{"@lydell/node-pty":"^1.2.0-beta.19"}}
---
