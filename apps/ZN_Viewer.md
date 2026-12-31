---
layout: app

permalink: /ZN_Viewer/
description: "Calcium imaging viewer and ROI analysis"
license: "MIT"

icons:
  - ZN_Viewer/icons/512x512/zn-viewer.png

screenshots:
  - ZN_Viewer/screenshot.png

authors:
  - name: "shenxicao"
    url: "https://github.com/shenxicao"

links:
  - type: GitHub
    url: shenxicao/zn-viewer
  - type: Download
    url: https://github.com/shenxicao/zn-viewer/releases

desktop:
  Desktop Entry:
    Name: ZN Viewer
    Exec: zn-viewer %U
    Terminal: false
    Type: Application
    Icon: zn-viewer
    StartupWMClass: ZN Viewer
    Comment: Calcium imaging viewer and ROI analysis
    Categories: Science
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
