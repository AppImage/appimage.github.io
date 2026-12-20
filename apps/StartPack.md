---
layout: app

permalink: /StartPack/
description: "Launch groups of applications and check network connectivity"
license: "GPL-3.0-only"

icons:
  - StartPack/icons/256x256/startpack.png
screenshots:
- https://raw.githubusercontent.com/hTTT9/StartPack/linux-v1.1.1/docs/linux/main-light.png

authors:
  - name: "hTTT9"
    url: "https://github.com/hTTT9"

links:
  - type: GitHub
    url: hTTT9/StartPack
  - type: Download
    url: https://github.com/hTTT9/StartPack/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: StartPack
    Name[ru]: Старт-пак
    GenericName: Application launcher
    GenericName[ru]: Запуск программ одной кнопкой
    Comment: Launch groups of applications and check network connectivity
    Comment[ru]: Запускайте группы программ и проверяйте доступность сервисов
    Exec: startpack
    Icon: startpack
    Terminal: false
    Categories: Network
    Keywords: zapret
    StartupWMClass: startpack
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://github.com/hTTT9/StartPack/releases/download/linux-updates/StartPack-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.16
    X-AppImage-Payload-License: GPL-3.0
---
