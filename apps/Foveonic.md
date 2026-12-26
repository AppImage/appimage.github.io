---
layout: app

permalink: /Foveonic/
description: "Edit and export Sigma X3F photographs"
license: "AGPL-3.0-or-later"

icons:
  - Foveonic/icons/512x512/app.foveonic.Foveonic.png
screenshots:
- https://foveonic.app/screenshots/workspace.png

authors:
  - name: "hank-bond"
    url: "https://github.com/hank-bond"

links:
  - type: GitHub
    url: hank-bond/foveonic
  - type: Download
    url: https://github.com/hank-bond/foveonic/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Foveonic
    GenericName: Photo Editor
    Comment: Edit and export Sigma X3F photographs
    Exec: foveonic-gui %f
    Icon: app.foveonic.Foveonic
    Terminal: false
    Categories: Graphics
    MimeType: image/x-sigma-x3f
    Keywords: raw
    StartupWMClass: app.foveonic.Foveonic
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|hank-bond|foveonic|latest|Foveonic-*-x86_64.AppImage.zsync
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
