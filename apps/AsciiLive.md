---
layout: app

permalink: /AsciiLive/
description: "128 live wallpapers for your desktop, built entirely from animated characters."

icons:
  - AsciiLive/icons/128x128/asciilive.png

screenshots:
  - AsciiLive/screenshot.png

authors:
  - name: "samet04"
    url: "https://github.com/samet04"

links:
  - type: GitHub
    url: samet04/AsciiLive
  - type: Download
    url: https://github.com/samet04/AsciiLive/releases

desktop:
  Desktop Entry:
    Name: AsciiLive
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: asciilive
    StartupWMClass: asciilive
    X-AppImage-Version: 1.9.0
    Comment: 128 live wallpapers for your desktop, built entirely from animated characters.
    Keywords: wallpaper
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"asciilive","productName":"AsciiLive","desktopName":"asciilive.desktop","version":"1.9.0","description":"ASCII live wallpapers for the Linux desktop","homepage":"https://samet04.github.io/AsciiLive/","author":{"name":"Samet Azak","email":"123873234+samet04@users.noreply.github.com"},"license":"CC-BY-NC-SA-4.0","private":true,"main":"src/main.js","dependencies":{"x11":"4.4.1"}}
---
