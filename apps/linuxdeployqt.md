---
layout: app

permalink: /linuxdeployqt/
description: "Bundle an application as an AppDir and/or AppImage"

icons:
  - linuxdeployqt/icons/scalable/linuxdeployqt.svg

screenshots:
  - linuxdeployqt/screenshot.png

authors:
  - name: "probonopd"
    url: "https://github.com/probonopd"

links:
  - type: GitHub
    url: probonopd/linuxdeployqt
  - type: Download
    url: https://github.com/probonopd/linuxdeployqt/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: linuxdeployqt
    Exec: linuxdeployqt
    Icon: linuxdeployqt
    Comment: Bundle an application as an AppDir and/or AppImage
    Terminal: true
    Categories: Development
    X-AppImage-Version: continuous
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|probonopd|linuxdeployqt|latest|linuxdeployqt*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.17
---
