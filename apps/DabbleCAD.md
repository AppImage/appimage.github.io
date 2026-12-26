---
layout: app

permalink: /DabbleCAD/
description: "One offline, open-source app for 3D design, laser projects, and depth maps. Tinkercad-style modeling; runs locally, no account needed."
license: "Apache-2.0"

icons:
  - DabbleCAD/icons/256x256/dabblecad.png

screenshots:
  - DabbleCAD/screenshot.png

authors:
  - name: "DJMcNewgent"
    url: "https://github.com/DJMcNewgent"

links:
  - type: GitHub
    url: DJMcNewgent/DabbleCAD
  - type: Download
    url: https://github.com/DJMcNewgent/DabbleCAD/releases

desktop:
  Desktop Entry:
    Name: DabbleCAD
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: dabblecad
    StartupWMClass: DabbleCAD
    X-AppImage-Version: 1.5.10
    Comment: One offline, open-source app for 3D design, laser projects, and depth maps.
      Tinkercad-style modeling
    Categories: Graphics
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|DJMcNewgent|DabbleCAD|latest|DabbleCAD-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"dabblecad","productName":"DabbleCAD","version":"1.5.10","description":"One offline, open-source app for 3D design, laser projects, and depth maps. Tinkercad-style modeling; runs locally, no account needed.","main":"electron/main.js","author":"DJMcNewgent","license":"Apache-2.0","homepage":"https://github.com/DJMcNewgent/DabbleCAD","repository":{"type":"git","url":"https://github.com/DJMcNewgent/DabbleCAD.git"},"bugs":{"url":"https://github.com/DJMcNewgent/DabbleCAD/issues"},"engines":{"node":">=24 <25"},"private":true}
---
