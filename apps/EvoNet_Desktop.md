---
layout: app

permalink: /EvoNet_Desktop/
description: "Siêu nhẹ (<15MB) AI Copilot tối ưu cho tiếng Việt & EvoNet-Studio Enterprise"
license: "MIT"

icons:
  - EvoNet_Desktop/icons/128x128/evonet-desktop.png

screenshots:
  - EvoNet_Desktop/screenshot.png

authors:
  - name: "phonghhd"
    url: "https://github.com/phonghhd"

links:
  - type: GitHub
    url: phonghhd/EvoNet-Desktop
  - type: Download
    url: https://github.com/phonghhd/EvoNet-Desktop/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Siêu nhẹ (<15MB) AI Copilot tối ưu cho tiếng Việt & EvoNet-Studio Enterprise
    Exec: evonet-desktop %U
    StartupWMClass: evonet-desktop
    Icon: evonet-desktop
    Name: EvoNet Desktop
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/evonet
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
