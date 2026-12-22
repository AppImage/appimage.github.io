---
layout: app

permalink: /Cable_Planner/
description: "Electron desktop app for planning and visualizing broadcast equipment cabling"

icons:
  - Cable_Planner/icons/1024x1024/lz-cable-planner.png

screenshots:
  - Cable_Planner/screenshot.png

authors:
  - name: "larszu"
    url: "https://github.com/larszu"

links:
  - type: GitHub
    url: larszu/cable-planner
  - type: Download
    url: https://github.com/larszu/cable-planner/releases

desktop:
  Desktop Entry:
    Name: LZ Cable Planner
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: lz-cable-planner
    StartupWMClass: LZ Cable Planner
    X-AppImage-Version: 9.18.10
    Comment: Electron desktop app for planning and visualizing broadcast equipment cabling
    Categories: Office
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

electron: {"name":"cable-planner","private":true,"version":"9.18.10","description":"Electron desktop app for planning and visualizing broadcast equipment cabling","author":{"name":"Lars Zumpe","email":"lizenz@zumpelars.de"},"license":"UNLICENSED","avplan":{"sourceLanguage":"en"},"homepage":"https://larszu.github.io/cable-planner/","repository":{"type":"git","url":"https://github.com/larszu/cable-planner.git"},"bugs":{"url":"https://github.com/larszu/cable-planner/issues"},"type":"commonjs","main":"dist/main/index.js","dependencies":{"@dnd-kit/core":"^6.3.1","@dnd-kit/sortable":"^10.0.0","@dnd-kit/utilities":"^3.2.2","@fontsource-variable/public-sans":"^5.3.0","@google/model-viewer":"^4.4.0","@modelcontextprotocol/sdk":"^1.30.0","@react-three/drei":"^10.7.7","@react-three/fiber":"^9.6.1","@types/qrcode":"^1.5.6","atem-connection":"^3.9.0","axios":"^1.18.1","bonjour-service":"^1.4.2","electron-updater":"^6.8.9","fast-xml-parser":"^5.12.1","fflate":"^0.8.3","html-to-image":"^1.11.13","jsbarcode":"^3.12.3","jspdf":"^4.2.1","keytar":"^7.9.0","lucide-react":"^1.21.0","qrcode":"^1.5.4","react":"^19.2.7","react-dom":"^19.2.7","reactflow":"^11.11.4","suncalc":"^1.9.0","three":"^0.185.0","three-mesh-bvh":"^0.8.3","three-stdlib":"^2.36.1","unpdf":"1.8.1","uuid":"^14.0.1","web-ifc":"0.0.79","ws":"^8.23.2","xlsx-js-style":"^1.2.0","y-webrtc":"^10.3.0","yaml":"^2.9.0","yjs":"^13.6.31","zod":"^4.6.5","zustand":"^5.0.14","zxing-wasm":"^3.1.3"},"overrides":{"tar":"^8.0.2","node-gyp":"^13.2.0","electron-updater":{"semver":"^7.8.6"},"app-builder-lib":{"semver":"^7.8.6"},"@google/model-viewer":{"three":"$three"}}}
---
