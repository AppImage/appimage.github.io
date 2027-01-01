---
layout: app

permalink: /RCT_Power_Control/
description: "OpenRCT – Native Qt6 Desktop-App für RCT Power Wechselrichter und Batteriespeicher"
license: "GPL-3.0"

icons:
  - RCT_Power_Control/icons/scalable/openrct.svg

screenshots:
  - RCT_Power_Control/screenshot.png

authors:
  - name: "mastertryce"
    url: "https://github.com/mastertryce"

links:
  - type: GitHub
    url: mastertryce/rct-power-control
  - type: Download
    url: https://github.com/mastertryce/rct-power-control/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OpenRCT
    GenericName: Photovoltaik- & Speicher-Steuerung
    Comment: OpenRCT – Native Qt6 Desktop-App für RCT Power Wechselrichter und Batteriespeicher
    Exec: openrct
    Icon: openrct
    Terminal: false
    Categories: Utility
    Keywords: OpenRCT
    StartupWMClass: openrct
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0
---
