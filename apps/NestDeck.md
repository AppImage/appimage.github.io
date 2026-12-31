---
layout: app

permalink: /NestDeck/
description: "SSH SFTP and RDP client"
license: "MIT"

icons:
  - NestDeck/icons/256x256/nestdeck.png

screenshots:
  - NestDeck/screenshot.png

authors:
  - name: "NNNNolan"
    url: "https://github.com/NNNNolan"

links:
  - type: GitHub
    url: NNNNolan/NestDeck
  - type: Download
    url: https://github.com/NNNNolan/NestDeck/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: NestDeck
    Comment: SSH SFTP and RDP client
    Exec: nestdeck
    Icon: nestdeck
    Terminal: false
    Categories: Network
    Keywords: SSH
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT
---
