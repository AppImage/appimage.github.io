---
layout: app

permalink: /TunnelConnect/
description: "SSH, V2Ray, VMess, VLESS, Trojan, SOCKS, and HTTP tunnel client"
license: "Apache-2.0"

icons:
  - TunnelConnect/icons/128x128/dev.tunnelconnect.App.png

screenshots:
  - TunnelConnect/screenshot.png

authors:
  - name: "auroxion"
    url: "https://github.com/auroxion"

links:
  - type: GitHub
    url: auroxion/tunnelconnect
  - type: Download
    url: https://github.com/auroxion/tunnelconnect/releases

desktop:
  Desktop Entry:
    Name: TunnelConnect
    Comment: SSH, V2Ray, VMess, VLESS, Trojan, SOCKS, and HTTP tunnel client
    Exec: tunnelconnect %f
    Icon: dev.tunnelconnect.App
    Terminal: false
    Type: Application
    Categories: Network
    Keywords: SSH
    MimeType: application/x-tunnelconnect-config
    StartupNotify: true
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
    X-AppImage-Payload-License: Apache-2.0
---
