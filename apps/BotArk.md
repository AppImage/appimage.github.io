---
layout: app

permalink: /BotArk/
description: "BotArk — all your personal AI agents in one native desktop workspace"
license: "MIT"

icons:
  - BotArk/icons/1024x1024/botark.png

screenshots:
  - BotArk/screenshot.png

authors:
  - name: "qybaihe"
    url: "https://github.com/qybaihe"

links:
  - type: GitHub
    url: qybaihe/botark
  - type: Download
    url: https://github.com/qybaihe/botark/releases

desktop:
  Desktop Entry:
    Name: BotArk
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: botark
    StartupWMClass: BotArk
    X-AppImage-Version: 0.31.0
    Comment: BotArk — all your personal AI agents in one native desktop workspace
    MimeType: x-scheme-handler/cuedev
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"botark","version":"0.31.0","private":false,"description":"BotArk — all your personal AI agents in one native desktop workspace","main":"./out/main/index.js","author":"qybaihe","license":"MIT","engines":{"node":">=22.19.0"},"dependencies":{"@meowsora/bloub-core":"^3.0.0","@meowsora/bloub-react":"^3.0.0","@modelcontextprotocol/sdk":"^1.32.2","@slack/socket-mode":"^3.2.0","@slack/web-api":"^8.10.0","@types/ws":"^8.18.2","electron-updater":"^6.8.11","hash-wasm":"^4.13.0","https-proxy-agent":"^9.1.0","katex":"^0.19.1","qrcode":"^1.5.4","socks-proxy-agent":"^10.1.0","undici":"^8.14.1","ws":"^8.23.2","yaml":"^2.9.1"},"repository":{"type":"git","url":"https://github.com/qybaihe/botark.git"},"homepage":"https://botark.space","bugs":{"url":"https://github.com/qybaihe/botark/issues"}}
---
