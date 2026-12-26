---
layout: app

permalink: /OpenMathpix/
description: "Snip any formula on screen and get LaTeX, with AI models running on your own computer."
license: "AGPL-3.0"

icons:
  - OpenMathpix/icons/1024x1024/openmathpix.png

screenshots:
  - OpenMathpix/screenshot.png

authors:
  - name: "JhuoW"
    url: "https://github.com/JhuoW"

links:
  - type: GitHub
    url: JhuoW/OpenMathpix
  - type: Download
    url: https://github.com/JhuoW/OpenMathpix/releases

desktop:
  Desktop Entry:
    Name: OpenMathpix
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: openmathpix
    StartupWMClass: openmathpix
    X-AppImage-Version: 2026.12.14
    GenericName: Formula Recognition
    Keywords: LaTeX
    Actions: snip
    Comment: Snip any formula on screen and get LaTeX, with AI models running on your
      own computer.
    Categories: Office
  Desktop Action snip:
    Name: New Snip
    Exec: "/opt/OpenMathpix/openmathpix --snip"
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"openmathpix","version":"2026.12.14","license":"AGPL-3.0-only","description":"Snip any formula on screen and get LaTeX, with AI models running on your own computer.","main":"./out/main/index.js","author":{"name":"Wei Zhuo","email":"jhuow@proton.me","url":"https://wei2hu0.github.io/"},"dependencies":{"axios":"^1.7.0","electron-store":"^8.2.0","katex":"^0.16.0","onnxruntime-node":"1.31.1","react":"^18.3.0","react-dom":"^18.3.0","react-markdown":"^10.0.0","rehype-katex":"^7.0.0","remark-math":"^6.0.0","sharp":"0.35.5","zustand":"^5.0.0"},"repository":{"type":"git","url":"https://github.com/JhuoW/OpenMathpix.git"},"desktopName":"openmathpix.desktop"}
---
