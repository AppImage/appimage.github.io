---
layout: app

permalink: /BladeVault/
description: "A sharp, local-first knife collection manager."
license: "MIT"

icons:
  - BladeVault/icons/128x128/bladevault.png

screenshots:
  - BladeVault/screenshot.png

authors:
  - name: "dedkola"
    url: "https://github.com/dedkola"

links:
  - type: GitHub
    url: dedkola/bladevault
  - type: Download
    url: https://github.com/dedkola/bladevault/releases

desktop:
  Desktop Entry:
    Name: BladeVault
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: bladevault
    StartupWMClass: bladevault
    X-AppImage-Version: 2.7.3
    Comment: A sharp, local-first knife collection manager.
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

electron: {"name":"bladevault","version":"2.7.3","private":true,"engines":{"node":"^24.18.1 || ^26.0.0"},"description":"A sharp, local-first knife collection manager.","license":"MIT","homepage":"https://github.com/dedkola/bladevault","repository":{"type":"git","url":"https://github.com/dedkola/bladevault.git"},"bugs":{"url":"https://github.com/dedkola/bladevault/issues"},"main":"electron/main.cjs","dependencies":{"@base-ui/react":"^1.9.0","@modelcontextprotocol/server":"^2.4.0","better-sqlite3":"^13.2.0","cheerio":"^1.2.0","class-variance-authority":"^0.7.1","clsx":"^2.1.1","echarts":"^6.1.0","electron-updater":"^6.8.11","jspdf":"^4.2.1","jspdf-autotable":"^5.0.9","lucide-react":"^1.88.0","next":"^16.4.6","playwright":"1.65.2","postcss":"^8.5.34","react":"^19.2.7","react-day-picker":"^10.0.2","react-dom":"^19.3.1","react-icons":"^5.7.0","react-markdown":"^10.1.0","remark-breaks":"^4.0.0","remark-gfm":"^4.0.1","shadcn":"^4.24.1","sharp":"^0.35.6","tailwind-merge":"^3.7.3","tar":"8.0.5","unzipper":"^0.12.5","yazl":"^3.3.1","zod":"^4.6.7"},"overrides":{"next":{"postcss":"^8.5.16"}},"allowScripts":{"unrs-resolver@1.12.2":true,"fsevents@2.3.3":true,"electron-winstaller@5.4.0":true,"esbuild@0.28.2":true,"better-sqlite3@13.0.3":true,"core-js@3.50.0":true,"workerd@1.20261104.1":true}}
---
