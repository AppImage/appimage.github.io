---
layout: app

permalink: /AvaNevis/
description: "Local audio recorder and transcriber for microphone, desktop audio, and audio files"
license: "MIT"

icons:
  - AvaNevis/icons/128x128/avanevis.png

screenshots:
  - AvaNevis/screenshot.png

authors:
  - name: "AmirArshad"
    url: "https://github.com/AmirArshad"

links:
  - type: GitHub
    url: AmirArshad/ava-nevis
  - type: Download
    url: https://github.com/AmirArshad/ava-nevis/releases

desktop:
  Desktop Entry:
    Name: AvaNevis
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: avanevis
    StartupWMClass: avanevis
    X-AppImage-Version: 0.5.1
    Comment: Local audio recorder and transcriber for microphone, desktop audio, and
      audio files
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

electron: {"name":"avanevis","version":"0.5.1","description":"Local audio recorder and transcriber for microphone, desktop audio, and audio files","main":"src/main.js","author":"AvaNevis","homepage":"https://github.com/AmirArshad/ava-nevis","desktopName":"avanevis","license":"MIT","dependencies":{"adm-zip":"0.6.1","dompurify":"3.5.1","electron-updater":"6.8.12","marked":"18.4.2"},"overrides":{"brace-expansion@1":"1.1.22","brace-expansion@2":"2.1.8","brace-expansion@5":"5.1.2","cross-spawn@7":"7.1.2","fast-uri":"3.1.9","global-agent@3":"^4.1.3","http-cache-semantics":"4.3.0","js-yaml":"4.3.2","semver@7":"7.8.6","tar":"8.0.4","undici@6":"6.29.1","undici@7":"7.30.2","minimatch@9":"11.0.10","minimatch@10":"11.0.10"}}
---
