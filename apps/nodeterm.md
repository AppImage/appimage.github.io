---
layout: app

permalink: /nodeterm/
description: "node-based terminal manager — multiple draggable, zoomable terminals on a single canvas."

icons:
  - nodeterm/icons/128x128/node-terminal.png

screenshots:
  - nodeterm/screenshot.png

authors:
  - name: "eneskirca"
    url: "https://github.com/eneskirca"

links:
  - type: GitHub
    url: eneskirca/nodeterm
  - type: Download
    url: https://github.com/eneskirca/nodeterm/releases

desktop:
  Desktop Entry:
    Name: nodeterm
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: node-terminal
    StartupWMClass: node-terminal
    X-AppImage-Version: 0.5.3
    Comment: node-based terminal manager — multiple draggable, zoomable terminals on
      a single canvas.
    MimeType: x-scheme-handler/nodeterm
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"node-terminal","version":"0.5.3","engines":{"node":"^22.22.2 || ^24.15.0 || >=26.0.0"},"description":"node-based terminal manager — multiple draggable, zoomable terminals on a single canvas.","author":{"name":"enes","email":"eneskirca@gmail.com"},"license":"BUSL-1.1","private":true,"main":"./out/main/index.js","dependencies":{"@xterm/addon-serialize":"^0.14.0","@xterm/addon-unicode11":"^0.9.0","@xterm/addon-web-links":"^0.11.0","@xterm/headless":"^6.0.0","dompurify":"^3.4.17","electron-updater":"^6.8.11","emoji-picker-react":"^4.22.2","lucide-react":"^1.62.0","marked":"^12.0.2","monaco-editor":"^0.57.0","node-pty":"^1.0.0","qrcode":"^1.5.4","sharp":"^0.35.5","smart-whisper":"^0.8.1","ssh2":"^1.17.0","tweetnacl":"^1.0.3","ws":"^8.22.0","zustand":"^5.0.16"},"overrides":{"monaco-editor":{"dompurify":"^3.4.14"},"@excalidraw/excalidraw":{"nanoid":"3.3.20","sass":"1.105.2","lodash-es":"4.18.1","katex":"0.19.0","mermaid":"12.2.0","@mermaid-js/parser":"2.0.1","@excalidraw/mermaid-to-excalidraw":{"nanoid":"5.1.16"}}}}
---
