---
layout: app

permalink: /Wild2Recomp/
description: "Build Wild2Recomp for the PS5 from your own game dump"
license: "GPL-3.0"

icons:
  - Wild2Recomp/icons/512x512/wild2recomp.png

screenshots:
  - Wild2Recomp/screenshot.png

authors:
  - name: "MochiKernel"
    url: "https://github.com/MochiKernel"

links:
  - type: GitHub
    url: MochiKernel/Wild2Recomp
  - type: Download
    url: https://github.com/MochiKernel/Wild2Recomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Wild2Recomp
    Comment: Build Wild2Recomp for the PS5 from your own game dump
    Exec: AppRun %f
    Icon: wild2recomp
    Categories: Utility
    Terminal: false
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
    X-AppImage-Glibc-Required: GLIBC_2.38
    X-AppImage-Payload-License: GPL-3.0
---
