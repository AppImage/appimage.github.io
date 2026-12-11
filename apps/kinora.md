---
layout: app

permalink: /kinora/
description: "kinora desktop: cloud dashboard + local Playwright trace viewer (Electron)."

icons:
  - kinora/icons/1024x1024/kinora.png

screenshots:
  - kinora/screenshot.png

authors:
  - name: "kinora-dev"
    url: "https://github.com/kinora-dev"

links:
  - type: GitHub
    url: kinora-dev/kinora
  - type: Download
    url: https://github.com/kinora-dev/kinora/releases

desktop:
  Desktop Entry:
    Name: kinora
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: kinora
    StartupWMClass: kinora
    X-AppImage-Version: 0.29.0
    Comment: 'kinora desktop: cloud dashboard + local Playwright trace viewer (Electron).'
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"@kinora/desktop","productName":"kinora","type":"module","version":"0.29.0","private":true,"description":"kinora desktop: cloud dashboard + local Playwright trace viewer (Electron).","author":"Joris Gallot","license":"FSL-1.1-MIT","main":"dist/main.cjs","dependencies":{"@kinora/core":"workspace:*","@kinora/trace-viewer":"workspace:*","@kinora/ui":"workspace:*","@lucide/vue":"^1.87.0","@sentry/electron":"^8.5.0","@trpc/client":"^11.28.3","@trpc/server":"^11.28.3","electron-updater":"^6.8.11","fflate":"^0.8.3","vue":"^3.5.47"}}
---
