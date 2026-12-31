---
layout: app

permalink: /QM-Transform/
description: "QM-Transform 现代化、开源的媒体格式转换工具"
license: "Apache-2.0"

icons:
  - QM-Transform/icons/256x256/qm-transform.png

screenshots:
  - QM-Transform/screenshot.png

authors:
  - name: "ayuanlmo"
    url: "https://github.com/ayuanlmo"

links:
  - type: GitHub
    url: ayuanlmo/qm-transform
  - type: Download
    url: https://github.com/ayuanlmo/qm-transform/releases

desktop:
  Desktop Entry:
    Name: QM-Transform
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: qm-transform
    StartupWMClass: QM-Transform
    X-AppImage-Version: 2.3.0
    Comment: QM-Transform 现代化、开源的媒体格式转换工具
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"qm-transform","version":"2.3.0","description":"QM-Transform 现代化、开源的媒体格式转换工具","main":"build/main.js","private":false,"author":"ayuanlmo <ayuanlmo@outlook.com>","license":"Apache","homepage":".","packageManager":"pnpm@10.4.1","os":["darwin","win32","linux"],"cpu":["x64","arm64"],"engines":{"node":">=22.13.0"},"dependencies":{"@dnd-kit/core":"^6.3.1","@dnd-kit/sortable":"^10.0.0","@dnd-kit/utilities":"^3.2.2","@fluentui/react-components":"^9.61.2","@fluentui/react-icons":"^2.0.292","@fluentui/react-nav-preview":"^0.13.2","@reduxjs/toolkit":"^2.6.1","app-path":"^4.0.0","electron-log":"^5.3.3","electron-updater":"^6.6.2","ffmpeg-static":"^5.3.0","ffprobe-static":"^3.1.0","fluent-ffmpeg":"^2.1.3","i18next":"^26.7.2","react":"^18.3.1","react-dom":"^18.3.1","react-i18next":"^15.4.1","react-redux":"^9.2.0","react-router-dom":"^7.4.0","systeminformation":"^5.33.26","uuid":"^11.1.0","zod":"^4.6.7"},"pnpm":{"onlyBuiltDependencies":["@parcel/watcher","electron","ffmpeg-static"]},"browserslist":{"production":[">0.2%","not dead","not op_mini all"],"development":["last 1 chrome version","last 1 firefox version","last 1 safari version"]}}
---
