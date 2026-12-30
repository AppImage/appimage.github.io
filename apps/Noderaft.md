---
layout: app

permalink: /Noderaft/
description: "Design interfaces on your phone, finish them on your desktop"
license: "GPL-3.0"

icons:
  - Noderaft/icons/scalable/noderaft.svg

screenshots:
  - Noderaft/screenshot.png

authors:
  - name: "qwukato"
    url: "https://github.com/qwukato"

links:
  - type: GitHub
    url: qwukato/noderaft
  - type: Download
    url: https://github.com/qwukato/noderaft/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Noderaft
    GenericName: Interface design editor
    GenericName[ru]: Редактор интерфейсов
    Comment: Design interfaces on your phone, finish them on your desktop
    Comment[ru]: Рисуйте интерфейсы на телефоне, доделывайте на компьютере
    Exec: noderaft %f
    Icon: noderaft
    Terminal: false
    Categories: Graphics
    MimeType: application/x-noderaft
    Keywords: design
    StartupNotify: true
    StartupWMClass: app-maket-MainKt
    X-AppImage-Version: 1.14.6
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
