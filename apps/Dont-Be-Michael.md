---
layout: app

permalink: /Dont-Be-Michael/
description: "An AI office for small business owners: Michael, your office manager, runs a team of AI agents on your own computer."
license: "MIT"

icons:
  - Dont-Be-Michael/icons/128x128/dontbemichael.png

screenshots:
  - Dont-Be-Michael/screenshot.png

authors:
  - name: "agentvivekkumar"
    url: "https://github.com/agentvivekkumar"

links:
  - type: GitHub
    url: agentvivekkumar/dontbemichael
  - type: Download
    url: https://github.com/agentvivekkumar/dontbemichael/releases

desktop:
  Desktop Entry:
    Name: Don't Be Michael
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: dontbemichael
    StartupWMClass: Don't Be Michael
    X-AppImage-Version: 0.7.0
    Comment: 'An AI office for small business owners: Michael, your office manager,
      runs a team of AI agents on your own computer.'
    MimeType: x-scheme-handler/dontbemichael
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
    X-AppImage-Payload-License: MIT

electron: {"name":"dontbemichael","version":"0.7.0","private":true,"description":"An AI office for small business owners: Michael, your office manager, runs a team of AI agents on your own computer.","main":"out/main/index.js","engines":{"node":">=20"},"author":"Vivek Kumar","homepage":"https://github.com/agentvivekkumar/dontbemichael","repository":{"type":"git","url":"https://github.com/agentvivekkumar/dontbemichael.git"},"dependencies":{"@xterm/addon-fit":"^0.10.0","@xterm/addon-unicode11":"^0.9.0","@xterm/addon-webgl":"^0.19.0","@xterm/headless":"^5.5.0","@xterm/xterm":"^5.5.0","better-sqlite3":"^11.10.0","electron-updater":"^6.8.9","fflate":"^0.8.3","i18next":"^26.3.6","imapflow":"^2.0.7","mailparser":"^3.9.28","node-pty":"^1.0.0","nodemailer":"^10.0.10","react":"^18.3.1","react-dom":"^18.3.1","react-i18next":"^17.0.11","react-markdown":"^10.1.0","remark-gfm":"^4.0.1","remark-parse":"^11.0.0","unified":"^11.0.5","unpdf":"^1.8.1","zustand":"^4.5.5"},"overrides":{"app-builder-lib":{"@electron/rebuild":"$@electron/rebuild"}}}
---
