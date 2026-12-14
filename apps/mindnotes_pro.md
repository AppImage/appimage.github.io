---
layout: app

permalink: /mindnotes_pro/
description: "A local-first floating desktop whiteboard for screen annotation, freehand drawing, and editable mind maps."
license: "MIT"

icons:
  - mindnotes_pro/icons/512x512/mindnotes-pro.png

screenshots:
  - mindnotes_pro/screenshot.png

authors:
  - name: "11suixing11"
    url: "https://github.com/11suixing11"

links:
  - type: GitHub
    url: 11suixing11/mindnotes-pro
  - type: Download
    url: https://github.com/11suixing11/mindnotes-pro/releases

desktop:
  Desktop Entry:
    Name: MindNotes Pro
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mindnotes-pro
    StartupWMClass: mindnotes-pro
    X-AppImage-Version: 5.2.0
    Comment: A local-first floating desktop whiteboard for screen annotation, freehand
      drawing, and editable mind maps.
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
    X-AppImage-Payload-License: MIT

electron: {"name":"mindnotes-pro","version":"5.2.0","type":"module","description":"A local-first floating desktop whiteboard for screen annotation, freehand drawing, and editable mind maps.","author":"11suixing11","homepage":"https://github.com/11suixing11/mindnotes-pro","repository":{"type":"git","url":"https://github.com/11suixing11/mindnotes-pro.git"},"desktopName":"mindnotes-pro.desktop","main":"dist-electron/main.mjs","engines":{"node":">=22.22.2"},"dependencies":{"jspdf":"^4.2.1","lucide-react":"^1.49.0","perfect-freehand":"^1.2.2","react":"^19.3.1","react-dom":"^19.3.1","zustand":"^5.0.15"}}
---
