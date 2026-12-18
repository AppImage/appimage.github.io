---
layout: app

permalink: /YouputDesk/
description: "YouTube Music desktop app with an equalizer, synced lyrics, themes, a mini player and global hotkeys"
license: "Apache-2.0"

icons:
  - YouputDesk/icons/128x128/youputdesk.png

screenshots:
  - YouputDesk/screenshot.png

authors:
  - name: "roderio"
    url: "https://github.com/roderio"

links:
  - type: GitHub
    url: roderio/youputdesk
  - type: Download
    url: https://github.com/roderio/youputdesk/releases

desktop:
  Desktop Entry:
    Name: YouputDesk
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: youputdesk
    StartupWMClass: YouputDesk
    X-AppImage-Version: 0.5.5
    Comment: YouTube Music desktop app with an equalizer, synced lyrics, themes, a mini
      player and global hotkeys
    Categories: AudioVideo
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"youputdesk","productName":"YouputDesk","version":"0.5.5","description":"YouTube Music desktop app with an equalizer, synced lyrics, themes, a mini player and global hotkeys","type":"module","main":"out/main/index.js","private":true,"dependencies":{"@xhayper/discord-rpc":"^1.5.1","electron-store":"^12.0.0","electron-updater":"^6.8.11","preact":"^11.2.0"},"allowScripts":{"esbuild@0.25.12":true,"esbuild@0.28.2":true,"electron-winstaller":false,"electron@44.11.6":true},"author":"roderio","homepage":"https://github.com/roderio/youputdesk","repository":{"type":"git","url":"https://github.com/roderio/youputdesk.git"},"license":"Apache-2.0","overrides":{"tar":"^8.1.2","minimatch@^9":"^11.0.10","minimatch@^10":"^11.0.10"}}
---
