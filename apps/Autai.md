---
layout: app

permalink: /Autai/
description: "Autai - AI-Powered Browser Automation"
license: "MIT"

icons:
  - Autai/icons/128x128/autai.png

screenshots:
  - Autai/screenshot.png

authors:
  - name: "upwindchange"
    url: "https://github.com/upwindchange"

links:
  - type: GitHub
    url: upwindchange/autai
  - type: Download
    url: https://github.com/upwindchange/autai/releases

desktop:
  Desktop Entry:
    Name: Autai
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: autai
    StartupWMClass: Autai
    X-AppImage-Version: 1.0.1
    Comment: Autai - AI-Powered Browser Automation
    Categories: Utility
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
    X-AppImage-Payload-License: MIT

electron: {"name":"autai","version":"1.0.1","private":true,"description":"Autai - AI-Powered Browser Automation","license":"MIT","author":"Yuwei Zhu <zyw@tutamail.com>","type":"module","main":"out/main/index.js","prettier":{"experimentalTernaries":true,"tabWidth":2,"useTabs":false},"debug":{"env":{"VITE_DEV_SERVER_URL":"http://127.0.0.1:7777/"}}}
---
