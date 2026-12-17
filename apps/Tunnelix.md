---
layout: app

permalink: /Tunnelix/
description: "Multi-protocol VPN and proxy client (SSTP, L2TP/IPsec, OpenVPN, V2Ray)"
license: "GPL-3.0"

icons:
  - Tunnelix/icons/128x128/tunnelix.png

screenshots:
  - Tunnelix/screenshot.png

authors:
  - name: "Wolfix-code"
    url: "https://github.com/Wolfix-code"

links:
  - type: GitHub
    url: Wolfix-code/Tunnelix
  - type: Download
    url: https://github.com/Wolfix-code/Tunnelix/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Tunnelix
    GenericName: VPN client
    Comment: Multi-protocol VPN and proxy client (SSTP, L2TP/IPsec, OpenVPN, V2Ray)
    Exec: Tunnelix %U
    Icon: tunnelix
    Terminal: false
    Categories: Network
    Keywords: vpn
    StartupWMClass: tunnelix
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
    X-AppImage-Payload-License: GPL-3.0
---
