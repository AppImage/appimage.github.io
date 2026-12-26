---
layout: app

permalink: /Kestrel/
description: "Monitoring, audio, clipboard, capture, and system tools for any Linux desktop"
license: "MIT"

icons:
  - Kestrel/icons/scalable/io.github.kamleshkc2002.Kestrel.svg

screenshots:
  - Kestrel/screenshot.png

authors:
  - name: "kamleshkc2002"
    url: "https://github.com/kamleshkc2002"

links:
  - type: GitHub
    url: kamleshkc2002/kestrel
  - type: Download
    url: https://github.com/kamleshkc2002/kestrel/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Kestrel
    Comment: Monitoring, audio, clipboard, capture, and system tools for any Linux desktop
    Exec: kestrel
    Icon: io.github.kamleshkc2002.Kestrel
    Terminal: false
    Categories: Utility
    Keywords: utility
    StartupNotify: true
    StartupWMClass: io.github.kamleshkc2002.Kestrel
    Actions: quit
    X-AppImage-Version: 1.2.0
  Desktop Action quit:
    Name: Quit Kestrel
    Exec: kestrel --command app.quit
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
    X-AppImage-Payload-License: MIT
---
