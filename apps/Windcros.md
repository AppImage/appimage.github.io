---
layout: app

permalink: /Windcros/
description: "Windcros is a fast, open-source browser with split-screen tabs, live Discord Rich Presence, and deep customization."
license: "MIT"

icons:
  - Windcros/icons/1024x1024/windcros.png

screenshots:
  - Windcros/screenshot.png

authors:
  - name: "Samiyyan"
    url: "https://github.com/Samiyyan"

links:
  - type: GitHub
    url: Samiyyan/windcros
  - type: Download
    url: https://github.com/Samiyyan/windcros/releases

desktop:
  Desktop Entry:
    Name: Windcros
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: windcros
    StartupWMClass: Windcros
    X-AppImage-Version: 1.0.0
    Comment: Windcros is a fast, open-source browser with split-screen tabs, live Discord
      Rich Presence, and deep customization.
    Categories: Network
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

electron: {"name":"windcros","productName":"Windcros","version":"1.0.0","description":"Windcros is a fast, open-source browser with split-screen tabs, live Discord Rich Presence, and deep customization.","main":"electron/main.js","author":{"name":"Windcros contributors","email":"windcros@users.noreply.github.com"},"license":"MIT","homepage":"https://github.com/windcros/windcros","repository":{"type":"git","url":"git+https://github.com/windcros/windcros.git"},"bugs":{"url":"https://github.com/windcros/windcros/issues"},"private":true,"engines":{"node":">=20"},"dependencies":{"@xhayper/discord-rpc":"^1.5.1"}}
---
