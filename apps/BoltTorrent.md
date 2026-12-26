---
layout: app

permalink: /BoltTorrent/
description: "Download and seed torrents"
license: "GPL-3.0-or-later"

icons:
  - BoltTorrent/icons/scalable/bolttorrent.svg

screenshots:
  - BoltTorrent/screenshot.png

authors:
  - name: "Piwqust"
    url: "https://github.com/Piwqust"

links:
  - type: GitHub
    url: Piwqust/BoltTorrent
  - type: Download
    url: https://github.com/Piwqust/BoltTorrent/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BoltTorrent
    GenericName: BitTorrent Client
    GenericName[ru]: Торрент-клиент
    Comment: Download and seed torrents
    Comment[ru]: Скачивает и раздаёт торренты
    Exec: bolttorrent %U
    Icon: bolttorrent
    Terminal: false
    Categories: Network
    Keywords: torrent
    Keywords[ru]: торрент
    MimeType: application/x-bittorrent
    StartupWMClass: bolttorrent
    X-AppImage-Version: 2.8.0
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: GPL-3.0
---
