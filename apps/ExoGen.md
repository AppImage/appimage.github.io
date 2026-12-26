---
layout: app

permalink: /ExoGen/
description: "A desktop application for generating AI images locally using Stable Diffusion models"
license: "MIT"

icons:
  - ExoGen/icons/512x512/exogen.png

screenshots:
  - ExoGen/screenshot.png

authors:
  - name: "andyngdz"
    url: "https://github.com/andyngdz"

links:
  - type: GitHub
    url: andyngdz/exogen
  - type: Download
    url: https://github.com/andyngdz/exogen/releases

desktop:
  Desktop Entry:
    Name: ExoGen
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: exogen
    StartupWMClass: ExoGen
    X-AppImage-Version: 1.20.1
    Comment: A desktop application for generating AI images locally using Stable Diffusion
      models
    Categories: Graphics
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

electron: {"name":"exogen","description":"A desktop application for generating AI images locally using Stable Diffusion models","version":"1.20.1","private":true,"packageManager":"pnpm@12.8.1","author":{"name":"Andy D. Nguyen","email":"info@andyng.dev"},"license":"MIT","repository":{"type":"git","url":"https://github.com/andyngdz/exogen.git"},"homepage":"https://github.com/andyngdz/exogen","main":"electron/main.js","dependencies":{"@heroui/react":"^3.2.6","@heroui/styles":"^3.2.6","@internationalized/date":"^3.12.4","@react-aria/interactions":"^3.25.6","@react-aria/ssr":"^3.10.1","@react-aria/utils":"^3.34.1","@tanstack/react-query":"^5.90.12","@tanstack/react-virtual":"^3.13.13","@uidotdev/usehooks":"^2.4.1","axios":"^1.18.0","clsx":"^2.1.1","core-js":"^3.47.0","dayjs":"^1.11.19","electron-log":"^5.4.3","electron-serve":"^3.0.0","electron-updater":"^6.6.2","es-toolkit":"^1.43.0","fix-path":"^5.0.0","framer-motion":"^12.23.26","immer":"^10.2.0","lucide-react":"^0.547.0","next":"^16.3.3","react":"^19.2.3","react-aria":"^3.52.1","react-aria-components":"^1.21.1","react-dom":"^19.2.3","react-hook-form":"^7.68.0","react-lottie":"^1.2.10","react-use":"^17.6.0","socket.io-client":"^4.8.1","strip-ansi":"^7.1.2","swiper":"^12.1.2","tailwindcss":"^4.1.18","tree-kill":"^1.2.2","zustand":"^5.0.9","zx":"^8.8.5"}}
---
