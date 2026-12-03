---
layout: app

permalink: /Wazzup/
description: "Chat on WhatsApp from your GNOME desktop"
license: "GPL-3.0-or-later"

icons:
  - Wazzup/icons/scalable/io.github.balthier82.Wazzup.svg

screenshots:
  - Wazzup/screenshot.png

authors:
  - name: "balthier82"
    url: "https://github.com/balthier82"

links:
  - type: GitHub
    url: balthier82/wazzup
  - type: Download
    url: https://github.com/balthier82/wazzup/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Wazzup
    GenericName: WhatsApp Client
    GenericName[it]: Client WhatsApp
    GenericName[fr]: Client WhatsApp
    GenericName[de]: WhatsApp-Client
    GenericName[es]: Cliente de WhatsApp
    Comment: Chat on WhatsApp from your GNOME desktop
    Comment[it]: Chatta su WhatsApp dal tuo desktop GNOME
    Comment[fr]: Discutez sur WhatsApp depuis votre bureau GNOME
    Comment[de]: Chatten Sie mit WhatsApp auf Ihrem GNOME-Desktop
    Comment[es]: Chatea en WhatsApp desde tu escritorio GNOME
    Exec: wazzup %U
    Icon: io.github.balthier82.Wazzup
    Terminal: false
    Categories: Network
    Keywords: whatsapp
    Keywords[it]: whatsapp
    Keywords[fr]: whatsapp
    Keywords[de]: whatsapp
    Keywords[es]: whatsapp
    MimeType: x-scheme-handler/whatsapp
    StartupNotify: true
    StartupWMClass: io.github.balthier82.Wazzup
    DBusActivatable: false
    X-GNOME-UsesNotifications: true
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|balthier82|wazzup|latest|Wazzup-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
