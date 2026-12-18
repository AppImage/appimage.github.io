---
layout: app

permalink: /DataBeam/
description: "GUI wrapper for croc and sendme: File transfer app, resume interrupted transfers"
license: "AGPL-3.0"

icons:
  - DataBeam/icons/128x128/databeam.png

screenshots:
  - DataBeam/screenshot.png

authors:
  - name: "vinay-winai"
    url: "https://github.com/vinay-winai"

links:
  - type: GitHub
    url: vinay-winai/DataBeam
  - type: Download
    url: https://github.com/vinay-winai/DataBeam/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: 'GUI wrapper for croc and sendme: File transfer app, resume interrupted
      transfers'
    Exec: databeam
    Icon: databeam
    Name: DataBeam
    Terminal: false
    Type: Application
    X-AppImage-Version: 1.0.3
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|vinay-winai|DataBeam|latest|DataBeam-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: AGPL-3.0
---
