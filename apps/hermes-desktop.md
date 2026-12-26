---
layout: app

permalink: /hermes-desktop/
description: "Hermes One is a native desktop app for installing, configuring, and chatting with Hermes Agent — a self-improving AI assistant with tool use, multi-platform messaging, and a closed learning loop."
license: "MIT"

icons:
  - hermes-desktop/icons/128x128/hermes-desktop.png

screenshots:
  - hermes-desktop/screenshot.png

authors:
  - name: "fathah"
    url: "https://github.com/fathah"

links:
  - type: GitHub
    url: fathah/hermes-desktop
  - type: Download
    url: https://github.com/fathah/hermes-desktop/releases

desktop:
  Desktop Entry:
    Name: Hermes One
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: hermes-desktop
    StartupWMClass: HermesOne
    X-AppImage-Version: 0.8.0
    Comment: Hermes One is a native desktop app for installing, configuring, and chatting
      with Hermes Agent — a self-improving AI assistant with tool use, multi-platform
      messaging, and a closed learning loop.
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

electron: {"name":"hermes-desktop","version":"0.8.0","description":"Hermes Agent Desktop — self-improving AI assistant","main":"./out/main/index.js","author":"fathah","homepage":"https://github.com/fathah/hermes-desktop","dependencies":{"@electron-toolkit/preload":"^3.0.2","@electron-toolkit/utils":"^4.0.0","@radix-ui/react-dialog":"^1.1.17","@react-three/drei":"^10.7.7","@react-three/fiber":"^9.5.0","@types/highlight.js":"^9.12.4","@types/react-syntax-highlighter":"^15.5.13","better-sqlite3":"^13.0.3","border-beam":"^1.3.0","date-fns":"^4.4.0","electron-updater":"^6.8.9","ethers":"^6.17.0","highlight.js":"^11.11.1","i18next":"^27.2.10","js-yaml":"^4.3.2","katex":"^0.19.1","lucide-react":"^1.7.0","motion":"^12.40.0","react-hot-toast":"^2.6.0","react-i18next":"^17.1.13","react-markdown":"^10.1.0","react-syntax-highlighter":"^16.1.1","rehype-katex":"^7.0.1","remark-gfm":"^4.0.1","remark-math":"^6.0.0","thinking-orbs":"^0.1.1","three":"^0.183.2","troika-three-text":"^0.52.4","ws":"^8.23.1"},"overrides":{"@electron/get":{"undici":"7.30.2"},"ethers":{"ws":"$ws"},"katex":"^0.19.1"}}
---
