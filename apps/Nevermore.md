---
layout: app

permalink: /Nevermore/
description: "An assistant powered Nostr desktop client with columns and web of trust"
license: "MIT"

icons:
  - Nevermore/icons/scalable/nevermore.svg

screenshots:
  - Nevermore/screenshot.png

authors:
  - name: "derekross"
    url: "https://github.com/derekross"

links:
  - type: GitHub
    url: derekross/nevermore
  - type: Download
    url: https://github.com/derekross/nevermore/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Nevermore
    GenericName: Nostr client
    Comment: An assistant powered Nostr desktop client with columns and web of trust
    Exec: nevermore %u
    Icon: nevermore
    Terminal: false
    Categories: Network
    MimeType: x-scheme-handler/nostr
    StartupWMClass: nevermore
    X-AppImage-Version: 1.0.21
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
