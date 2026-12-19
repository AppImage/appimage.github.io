---
layout: app

permalink: /AirLink/
description: "Linux, Windows ve Android cihazlarınız arasında dosya, pano, bildirim ve arama"

icons:
  - AirLink/icons/256x256/airlink.png

screenshots:
  - AirLink/screenshot.png

authors:
  - name: "kasimtmc"
    url: "https://github.com/kasimtmc"

links:
  - type: GitHub
    url: kasimtmc/AirLink
  - type: Download
    url: https://github.com/kasimtmc/AirLink/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: AirLink
    GenericName: Device link
    Comment: Linux, Windows ve Android cihazlarınız arasında dosya, pano, bildirim ve
      arama
    Exec: airlink %F
    Icon: airlink
    Terminal: false
    Categories: Network
    Keywords: phone
    StartupWMClass: airlink
    MimeType: application/octet-stream
    X-AppImage-Version: 0.5.5
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|kasimtmc|AirLink|latest|AirLink-*-x86_64.AppImage.zsync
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
---
