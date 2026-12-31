---
layout: app

permalink: /omniget/
description: "Download videos and courses and run coding agents on a canvas"
license: "GPL-3.0"

icons:
  - omniget/icons/128x128/omniget.png

screenshots:
  - omniget/screenshot.png

authors:
  - name: "tonhowtf"
    url: "https://github.com/tonhowtf"

links:
  - type: GitHub
    url: tonhowtf/omniget
  - type: Download
    url: https://github.com/tonhowtf/omniget/releases

desktop:
  Desktop Entry:
    Categories: Network
    GenericName: Download Manager
    Keywords: omniget
    Comment: Download videos and courses and run coding agents on a canvas
    Exec: omniget
    StartupWMClass: omniget
    Icon: omniget
    Name: OmniGet
    Terminal: false
    Type: Application
    MimeType: application/x-bittorrent
    X-AppImage-Homepage: https://getomniget.com
    X-AppImage-Name: OmniGet
    X-AppImage-Version: 1.0.5
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/tonhowtf/omniget
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|tonhowtf|omniget|latest|*_amd64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0
---
