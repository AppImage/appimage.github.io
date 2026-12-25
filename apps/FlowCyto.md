---
layout: app

permalink: /FlowCyto/
description: "Open-source, local-first, AI-native flow cytometry workbench"
license: "MIT"

icons:
  - FlowCyto/icons/128x128/flowcyto-desktop.png

screenshots:
  - FlowCyto/screenshot.png

authors:
  - name: "jameshyojaelee"
    url: "https://github.com/jameshyojaelee"

links:
  - type: GitHub
    url: jameshyojaelee/FlowCyto
  - type: Download
    url: https://github.com/jameshyojaelee/FlowCyto/releases

desktop:
  Desktop Entry:
    Categories: Science
    Comment: Open-source, local-first, AI-native flow cytometry workbench
    Exec: flowcyto-desktop %F
    StartupWMClass: flowcyto-desktop
    Icon: flowcyto-desktop
    Name: FlowCyto
    Terminal: false
    Type: Application
    MimeType: application/vnd.isac.fcs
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
    X-AppImage-Payload-License: MIT
---
