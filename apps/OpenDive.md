---
layout: app

permalink: /OpenDive/
description: "Control your desktop by voice or text"
license: "MIT"

icons:
  - OpenDive/icons/1024x1024/opendive.png
screenshots:
- https://raw.githubusercontent.com/elreco/opendive/main/docs/screenshots/appimage.png

authors:
  - name: "elreco"
    url: "https://github.com/elreco"

links:
  - type: GitHub
    url: elreco/opendive
  - type: Download
    url: https://github.com/elreco/opendive/releases

desktop:
  Desktop Entry:
    Name: OpenDive
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: opendive
    StartupWMClass: OpenDive
    X-AppImage-Version: 1.11.16
    Comment: Control your desktop by voice or text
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: MIT

electron: {"name":"opendive","productName":"OpenDive","version":"1.11.16","private":true,"description":"Control your desktop by voice or text","author":"elreco and OpenDive contributors","main":"app/main.js","bin":{"opendive":"bin/opendive.cjs"},"dependencies":{"@google/genai":"3.11.0","@modelcontextprotocol/sdk":"1.32.2","@tesseract.js-data/eng":"1.0.0","@trycua/cua-driver":"0.86.0","electron-updater":"6.8.11","eventsource-parser":"3.1.1","koffi":"^3.5.0","marked":"18.4.1","openai":"7.76.0","tesseract-wasm":"0.11.0","ws":"^8.23.2","zod":"4.6.7"},"license":"MIT","repository":{"type":"git","url":"git+https://github.com/elreco/opendive.git"},"homepage":"https://github.com/elreco/opendive","bugs":{"url":"https://github.com/elreco/opendive/issues"},"engines":{"node":">=22.13.0"},"overrides":{"@electron/asar":"$@electron/asar","tar":"8.1.8","minimatch@>=7":"11.0.13","semver@7":"7.8.6","plist":"5.0.1"}}
---
