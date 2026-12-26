---
layout: app

permalink: /Remio_Host/
description: "Share this computer with your Remio devices"

icons:
  - Remio_Host/icons/512x512/net.remio.Host.png

screenshots:
  - Remio_Host/screenshot.png

authors:
  - name: "remioapp"
    url: "https://github.com/remioapp"

links:
  - type: GitHub
    url: remioapp/releases
  - type: Download
    url: https://github.com/remioapp/releases/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Remio Host
    Comment: Share this computer with your Remio devices
    Exec: remio-host --gui
    Icon: net.remio.Host
    Terminal: false
    Categories: Network
    Keywords: remio
    StartupNotify: true
    X-AppImage-Version: 4.0.0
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
---
