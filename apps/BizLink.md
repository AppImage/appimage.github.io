---
layout: app

permalink: /BizLink/
description: "Skype for Business Server client"
license: "GPL-2.0"

icons:
  - BizLink/icons/128x128/bizlink.png

screenshots:
  - BizLink/screenshot.png

authors:
  - name: "remyweinstein"
    url: "https://github.com/remyweinstein"

links:
  - type: GitHub
    url: remyweinstein/bizlink
  - type: Download
    url: https://github.com/remyweinstein/bizlink/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BizLink
    Comment: Skype for Business Server client
    Comment[de]: Client für Skype for Business Server
    Comment[es]: Cliente de Skype for Business Server
    Comment[fr]: Client Skype for Business Server
    Comment[pt_BR]: Cliente do Skype for Business Server
    Comment[ru]: Клиент Skype for Business Server
    Comment[zh_CN]: Skype for Business Server 客户端
    Exec: bizlink
    Icon: bizlink
    Terminal: false
    Categories: Network
    StartupWMClass: bizlink
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-2.0
---
