---
layout: app

permalink: /Elevenpoint/
description: "Elevenpoint desktop app"

icons:
  - Elevenpoint/icons/1024x1024/elevenpoint.png

screenshots:
  - Elevenpoint/screenshot.png

authors:
  - name: "portseif"
    url: "https://github.com/portseif"

links:
  - type: GitHub
    url: portseif/elevenpoint-releases
  - type: Download
    url: https://github.com/portseif/elevenpoint-releases/releases

desktop:
  Desktop Entry:
    Name: Elevenpoint
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: elevenpoint
    StartupWMClass: elevenpoint
    X-AppImage-Version: 0.1.10
    Comment: Elevenpoint desktop app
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

electron: {"name":"@elevenpoint/desktop","productName":"Elevenpoint","desktopName":"elevenpoint.desktop","homepage":"https://elevenpoint.app","version":"0.1.10","private":true,"description":"Elevenpoint desktop app","main":"./out/main/index.js","author":"portseif","dependencies":{"@elevenpoint/engine":"workspace:*"}}
---
