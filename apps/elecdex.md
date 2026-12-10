---
layout: app

permalink: /elecdex/
description: "A science-fiction desktop terminal emulator and system monitor. A modern rewrite of eDEX-UI."
license: "GPL-3.0"

icons:
  - elecdex/icons/1024x1024/elecdex.png

screenshots:
  - elecdex/screenshot.png

authors:
  - name: "kurouna"
    url: "https://github.com/kurouna"

links:
  - type: GitHub
    url: kurouna/elecdex
  - type: Download
    url: https://github.com/kurouna/elecdex/releases

desktop:
  Desktop Entry:
    Name: elecdex
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: elecdex
    StartupWMClass: elecdex
    X-AppImage-Version: 0.1.11
    Categories: System
    Comment: A science-fiction desktop terminal emulator and system monitor. A modern
      rewrite of eDEX-UI.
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"elecdex","productName":"elecdex","version":"0.1.11","private":true,"description":"A science-fiction desktop terminal emulator and system monitor. A modern rewrite of eDEX-UI.","homepage":"https://github.com/kurouna/elecdex","repository":{"type":"git","url":"git+https://github.com/kurouna/elecdex.git"},"bugs":{"url":"https://github.com/kurouna/elecdex/issues"},"license":"GPL-3.0-only","type":"module","main":"out/main/index.js","engines":{"node":">=22"},"author":{"name":"kurouna","url":"https://github.com/kurouna"},"dependencies":{"@anthropic-ai/sdk":"1.17.0","@ip-location-db/geo-whois-asn-country-mmdb":"^2.3.2026061719","@xterm/addon-serialize":"^0.14.0","@xterm/addon-unicode11":"^0.9.0","@xterm/headless":"^6.0.0","fast-xml-parser":"^5.12.1","mmdb-lib":"^3.0.5","node-pty":"1.2.0-beta.19","sucrase":"3.35.1","systeminformation":"^5.33.32","zod":"^4.6.7"},"overrides":{"global-agent":"4.1.3"}}
---
