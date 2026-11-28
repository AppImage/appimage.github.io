---
layout: app

permalink: /Crannia/
description: "Crannia desktop GUI"
license: "Apache-2.0"

icons:
  - Crannia/icons/512x512/crannia-gui.png

screenshots:
  - Crannia/screenshot.png

authors:
  - name: "hfyjq"
    url: "https://github.com/hfyjq"

links:
  - type: GitHub
    url: hfyjq/Crannia
  - type: Download
    url: https://github.com/hfyjq/Crannia/releases

desktop:
  Desktop Entry:
    Name: Crannia
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: crannia-gui
    StartupWMClass: crannia-gui
    X-AppImage-Version: 1.2.0
    Comment: Crannia desktop GUI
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"crannia-gui","desktopName":"crannia-gui","private":true,"version":"1.2.0","description":"Crannia desktop GUI","author":"Crannia","license":"Apache-2.0","main":"apps/desktop/main.cjs","workspaces":["packages/*"],"dependencies":{"dompurify":"^3.4.17","lucide-react":"^1.52.0","mermaid":"^12.2.0","react":"^19.3.0","react-dom":"^19.3.0"}}
---
