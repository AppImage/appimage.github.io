---
layout: app

permalink: /SSHSpan/
description: "SSH Key Manager - Cross-platform SSH key management with Bitwarden sync"
license: "MIT"

icons:
  - SSHSpan/icons/128x128/sshspan.png

screenshots:
  - SSHSpan/screenshot.png

authors:
  - name: "AGSQ11"
    url: "https://github.com/AGSQ11"

links:
  - type: GitHub
    url: AGSQ11/SSHSpan
  - type: Download
    url: https://github.com/AGSQ11/SSHSpan/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: SSH Key Manager - Cross-platform SSH key management with Bitwarden sync
    Exec: sshspan
    StartupWMClass: sshspan
    Icon: sshspan
    Name: SSHSpan
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/sshspan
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
