---
layout: app

permalink: /PaperReader/
description: "A local PDF and webpage reader with AI chat"
license: "MIT"

icons:
  - PaperReader/icons/512x512/paperlens.png

screenshots:
  - PaperReader/screenshot.png

authors:
  - name: "achaudhary2304"
    url: "https://github.com/achaudhary2304"

links:
  - type: GitHub
    url: achaudhary2304/paperreader
  - type: Download
    url: https://github.com/achaudhary2304/paperreader/releases

desktop:
  Desktop Entry:
    Name: PaperReader
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: paperlens
    StartupWMClass: paperlens
    X-AppImage-Version: 0.4.39
    Comment: A local PDF and webpage reader with AI chat
    Categories: Education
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

electron: {"name":"paperlens","version":"0.4.39","description":"A local PDF and webpage reader with AI chat","author":{"name":"Aryan Chaudhary","email":"f20230651@pilani.bits-pilani.ac.in"},"license":"MIT","repository":"https://github.com/achaudhary2304/paperreader","main":"desktop/main.js","desktopName":"paperlens.desktop","private":true,"type":"module","dependencies":{"@langchain/core":"^1.2.17","@langchain/langgraph":"^1.5.0","@modelcontextprotocol/client":"^2.3.1","@modelcontextprotocol/server":"^2.3.1","@mozilla/readability":"^0.6.0","dotenv":"^18.0.7","electron-updater":"^6.8.11","express":"^5.3.0","ipaddr.js":"^2.5.0","linkedom":"^0.18.13","mathjs":"^15.2.0","zod":"^4.6.7"}}
---
