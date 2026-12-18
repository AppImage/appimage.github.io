---
layout: app

permalink: /LV_Studio/
description: "Visual UI designer for LVGL with an MCP server for AI agents"
license: "MIT"

icons:
  - LV_Studio/icons/128x128/lv-studio.png

screenshots:
  - LV_Studio/screenshot.png

authors:
  - name: "georgewoodall82"
    url: "https://github.com/georgewoodall82"

links:
  - type: GitHub
    url: georgewoodall82/lv-studio
  - type: Download
    url: https://github.com/georgewoodall82/lv-studio/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: LV Studio
    GenericName: LVGL UI Designer
    Comment: Visual UI designer for LVGL with an MCP server for AI agents
    Exec: lv-studio %f
    Icon: lv-studio
    Terminal: false
    Categories: Development
    MimeType: application/x-lvstudio
    StartupWMClass: lv-studio
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|georgewoodall82|lv-studio|latest|LV-Studio-x86_64.AppImage.zsync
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
