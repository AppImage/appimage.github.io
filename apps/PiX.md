---
layout: app

permalink: /PiX/
description: "Graph-first Electron workbench for Pi Agent"
license: "MPL-2.0"

icons:
  - PiX/icons/1254x1254/pix-desktop.png

screenshots:
  - PiX/screenshot.png

authors:
  - name: "huang-sh"
    url: "https://github.com/huang-sh"

links:
  - type: GitHub
    url: huang-sh/PiX
  - type: Download
    url: https://github.com/huang-sh/PiX/releases

desktop:
  Desktop Entry:
    Name: PiX
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pix-desktop
    StartupWMClass: pix
    X-AppImage-Version: 0.2.0
    Comment: Graph-first Electron workbench for Pi Agent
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MPL-2.0

electron: {"name":"pix","version":"0.2.0","private":true,"license":"MPL-2.0","desktopName":"pix","type":"module","description":"Graph-first Electron workbench for Pi Agent","main":"out/main/index.js","engines":{"node":">=22.19.0"},"dependencies":{"@earendil-works/pi-ai":"1.7.0","@earendil-works/pi-coding-agent":"1.7.0","@earendil-works/pi-tui":"1.7.0","@lucide/vue":"^1.39.0","@vue-flow/core":"^1.48.2","@vue-flow/minimap":"^1.5.4","@xterm/addon-fit":"^0.11.0","@xterm/xterm":"^6.1.0-beta.304","diff":"8.0.4","fuzzysort":"^4.0.2","katex":"^0.18.7","markstream-vue":"^2.0.6","node-pty":"^1.2.0-beta.15","pdfjs-dist":"^6.3.289","pinia":"^4.0.3","proper-lockfile":"4.1.2","reka-ui":"^2.10.4","typebox":"1.3.27","undici":"8.10.2","vue":"^3.5.42","vue-i18n":"^11.4.10","ws":"8.21.0","yaml":"^2.9.0"},"allowScripts":{"electron@44.4.4":true,"node-pty@1.2.0-beta.15":true},"bin":{"pix":"bin/pix.mjs"}}
---
