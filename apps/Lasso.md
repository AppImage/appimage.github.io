---
layout: app

permalink: /Lasso/
description: "A window on your lasso"

icons:
  - Lasso/icons/128x128/lasso-desktop.png

screenshots:
  - Lasso/screenshot.png

authors:
  - name: "execution-associates"
    url: "https://github.com/execution-associates"

links:
  - type: GitHub
    url: execution-associates/lasso
  - type: Download
    url: https://github.com/execution-associates/lasso/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: A window on your lasso
    Exec: lasso-desktop %U
    StartupWMClass: lasso-desktop
    Icon: lasso-desktop
    Name: Lasso
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/lasso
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
