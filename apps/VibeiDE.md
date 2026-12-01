---
layout: app

permalink: /VibeiDE/
description: "Local task orchestration for subscription-authenticated Codex and Claude Code sessions."

icons:
  - VibeiDE/icons/1024x1024/vibeide.png

screenshots:
  - VibeiDE/screenshot.png

authors:

links:

desktop:
  Desktop Entry:
    Name: VibeiDE
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: vibeide
    StartupWMClass: com.relay.queue
    X-AppImage-Version: 0.10.25
    Comment: Local task orchestration for subscription-authenticated Codex and Claude
      Code sessions.
    MimeType: x-scheme-handler/vibeide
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"cc-relay","productName":"VibeiDE","desktopName":"com.relay.queue.desktop","version":"0.10.25","private":true,"type":"module","main":"src/electron-main.mjs","description":"Local task orchestration for subscription-authenticated Codex and Claude Code sessions.","author":"Patrik Kelemen","license":"UNLICENSED","repository":{"type":"git","url":"git+https://github.com/Crowie-s-r-o/CC-Relay.git"},"homepage":"https://vibeide.dev","bugs":{"url":"https://github.com/Crowie-s-r-o/CC-Relay/issues"},"engines":{"node":">=24.0.0"},"dependencies":{"@xterm/addon-fit":"^0.11.0","@xterm/addon-serialize":"^0.14.0","@xterm/addon-webgl":"^0.19.0","@xterm/headless":"^6.0.0","@xterm/xterm":"^6.0.0","electron-updater":"6.8.9","node-pty":"1.1.0","qrcode-generator":"2.0.4","sherpa-onnx-node":"2.0.0","three":"^0.185.1","ws":"^8.21.3"},"overrides":{"node-gyp@12.4.0":{"tinyglobby":"npm:glob@14.0.6"}}}
---
