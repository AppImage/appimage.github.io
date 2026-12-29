---
layout: app

permalink: /Better_Robinhood/
description: "Cross-platform desktop wrapper for Better Robinhood with local BFF runtime and automatic updates."
license: "MIT"

icons:
  - Better_Robinhood/icons/1024x1024/better-robinhood.png

screenshots:
  - Better_Robinhood/screenshot.png

authors:
  - name: "donoage"
    url: "https://github.com/donoage"

links:
  - type: GitHub
    url: donoage/better-robinhood
  - type: Download
    url: https://github.com/donoage/better-robinhood/releases

desktop:
  Desktop Entry:
    Name: Better Robinhood
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: better-robinhood
    StartupWMClass: Better Robinhood
    X-AppImage-Version: 0.2.37
    Comment: Cross-platform desktop wrapper for Better Robinhood with local BFF runtime
      and automatic updates.
    Categories: Finance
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

electron: {"name":"@better-robinhood/desktop","version":"0.2.37","description":"Cross-platform desktop wrapper (macOS, Windows, and Linux) for Better Robinhood","homepage":"https://github.com/donoage/better-robinhood","author":"Better Robinhood Contributors","main":"./dist/main.js","type":"module","dependencies":{"electron-updater":"^6.8.11"}}
---
