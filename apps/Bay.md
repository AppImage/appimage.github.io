---
layout: app

permalink: /Bay/
description: "Your tabs, finally in order"
license: "Apache-2.0"

icons:
  - Bay/icons/scalable/bay.svg

screenshots:
  - Bay/screenshot.png

authors:
  - name: "krishkalaria12"
    url: "https://github.com/krishkalaria12"

links:
  - type: GitHub
    url: krishkalaria12/bay
  - type: Download
    url: https://github.com/krishkalaria12/bay/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: Bay
    GenericName: Web Browser
    Comment: Your tabs, finally in order
    Exec: bay %U
    Icon: bay
    Terminal: false
    StartupNotify: true
    StartupWMClass: Bay
    Categories: Network
    Keywords: web
    MimeType: text/html
    Actions: new-window
    X-AppImage-Version: 1.0.1
  Desktop Action new-window:
    Name: New Window
    Exec: bay --new-window
  Desktop Action new-private-window:
    Name: New Private Window
    Exec: bay --incognito
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://baybrowser.in/linux/Bay-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: Apache-2.0
---
