---
layout: app

permalink: /Termpaper/
description: "A terminal whose panes can show pages, images and canvases"

icons:
  - Termpaper/icons/128x128/termpaper.png

screenshots:
  - Termpaper/screenshot.png

authors:
  - name: "hanoixan"
    url: "https://github.com/hanoixan"

links:
  - type: GitHub
    url: hanoixan/termpaper
  - type: Download
    url: https://github.com/hanoixan/termpaper/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Termpaper
    Comment: A terminal whose panes can show pages, images and canvases
    Exec: termpaper
    Icon: termpaper
    Categories: Development
    Keywords: terminal
    Terminal: false
    X-TerminalArgExec: "-e"
    X-ExecArg: "-e"
    X-TerminalArgTitle: "--title="
    X-TerminalArgDir: "--working-directory="
    X-TerminalArgHold: "--hold"
    StartupNotify: true
    StartupWMClass: termpaper
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
---
