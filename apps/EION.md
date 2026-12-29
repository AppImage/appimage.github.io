---
layout: app

permalink: /EION/
description: "Private messenger"
license: "LicenseRef-proprietary=https://eion.network/terms/"

icons:
  - EION/icons/256x256/EION.png

screenshots:
  - EION/screenshot.png

authors:
  - name: "eichat"
    url: "https://github.com/eichat"

links:
  - type: GitHub
    url: eichat/eion-network
  - type: Download
    url: https://github.com/eichat/eion-network/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: EION
    Comment: Private messenger
    Exec: ei %u
    Icon: EION
    Categories: Network
    Terminal: false
    StartupWMClass: network.eion.app
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|eichat|eion-network|latest|EION-x86_64.AppImage.zsync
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
---
