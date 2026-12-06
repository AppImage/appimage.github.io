---
layout: app

permalink: /BrisaSync/
description: "Sincronize Google Drive, OneDrive, Dropbox e Nextcloud com pastas deste computador"
license: "MIT"

icons:
  - BrisaSync/icons/128x128/brisasync.png

screenshots:
  - BrisaSync/screenshot.png

authors:
  - name: "fabio-agreles"
    url: "https://github.com/fabio-agreles"

links:
  - type: GitHub
    url: fabio-agreles/BrisaSync
  - type: Download
    url: https://github.com/fabio-agreles/BrisaSync/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BrisaSync
    GenericName: Sincronização em nuvem
    Comment: Sincronize Google Drive, OneDrive, Dropbox e Nextcloud com pastas deste
      computador
    Exec: brisasync
    Icon: brisasync
    Terminal: false
    Categories: Network
    Keywords: drive
    StartupNotify: true
    StartupWMClass: brisasync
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
