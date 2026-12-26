---
layout: app

permalink: /zhongyu_copybook/
description: "钟毓字帖生成器（中英文字帖）"
license: "Apache-2.0"

icons:
  - zhongyu_copybook/icons/128x128/zhy-en-copybook-electron.png

screenshots:
  - zhongyu_copybook/screenshot.png

authors:
  - name: "pollybird"
    url: "https://github.com/pollybird"

links:
  - type: GitHub
    url: pollybird/zhongyu_copybook
  - type: Download
    url: https://github.com/pollybird/zhongyu_copybook/releases

desktop:
  Desktop Entry:
    Name: 钟毓字帖生成器
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: zhy-en-copybook-electron
    StartupWMClass: 钟毓字帖生成器
    X-AppImage-Version: 3.0.1
    Comment: 钟毓字帖生成器（中英文字帖）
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"zhy-en-copybook-electron","version":"3.0.1","description":"钟毓字帖生成器（中英文字帖）","main":"out/main/index.js","author":"泰州姜堰钟毓信息技术有限公司","license":"Apache-2.0","dependencies":{"tesseract.js":"^7.0.0","electron-updater":"^6.8.9"}}
---
