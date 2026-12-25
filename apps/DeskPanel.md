---
layout: app

permalink: /DeskPanel/
description: "Use a phone as a control panel for this PC"
license: "MIT"

icons:
  - DeskPanel/icons/256x256/deskpanel.png

screenshots:
  - DeskPanel/screenshot.png

authors:
  - name: "teamnils"
    url: "https://github.com/teamnils"

links:
  - type: GitHub
    url: teamnils/DeskPanel
  - type: Download
    url: https://github.com/teamnils/DeskPanel/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: DeskPanel
    Comment: Use a phone as a control panel for this PC
    Comment[de]: Das Handy als Bedienfeld für diesen PC
    Exec: deskpanel
    Icon: deskpanel
    Terminal: false
    Categories: Utility
    StartupNotify: false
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
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT
---
