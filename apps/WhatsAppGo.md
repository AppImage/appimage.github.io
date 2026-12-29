---
layout: app

permalink: /WhatsAppGo/
description: "Low-memory native WhatsApp client"
license: "GPL-3.0-or-later"

icons:
  - WhatsAppGo/icons/scalable/org.whatsappgo.Desktop.svg

screenshots:
  - WhatsAppGo/screenshot.png

authors:
  - name: "shukiv"
    url: "https://github.com/shukiv"

links:
  - type: GitHub
    url: shukiv/whatsappgo
  - type: Download
    url: https://github.com/shukiv/whatsappgo/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: WhatsAppGo
    Comment: Low-memory native WhatsApp client
    Exec: whatsappgo
    Icon: org.whatsappgo.Desktop
    Terminal: false
    Categories: Network
    StartupNotify: true
    StartupWMClass: WhatsAppGo
    X-GNOME-UsesNotifications: true
    DBusActivatable: false
    Keywords: WhatsApp
    X-AppImage-Version: 0.1.33
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|shukiv|whatsappgo|latest|WhatsAppGo-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
