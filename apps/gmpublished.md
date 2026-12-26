---
layout: app

permalink: /gmpublished/
description: "Native Workshop publishing and addon inspection utility for Garry's Mod."
license: "GPL-3.0"

icons:
  - gmpublished/icons/128x128/gmpublished.png

screenshots:
  - gmpublished/screenshot.png

authors:
  - name: "charles-mills"
    url: "https://github.com/charles-mills"

links:
  - type: GitHub
    url: charles-mills/gmpublished
  - type: Download
    url: https://github.com/charles-mills/gmpublished/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: gmpublished
    GenericName: Workshop Publisher
    Comment: Native Workshop publishing and addon inspection utility for Garry's Mod.
    Exec: gmpublished %f
    Icon: gmpublished
    Terminal: false
    StartupNotify: true
    StartupWMClass: gmpublished
    Categories: Utility
    Keywords: garrysmod
    MimeType: application/x-garrys-mod-addon
    X-AppImage-Version: 0.2.5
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
    X-AppImage-Payload-License: GPL-3.0
---
