---
layout: app

permalink: /BuildFinch/
description: "Track Expo EAS builds and download mobile packages"
license: "MIT"

icons:
  - BuildFinch/icons/256x256/io.github.michealmueller.BuildFinch.png
screenshots:
- https://raw.githubusercontent.com/michealmueller/BuildFinch/e6063e4f75ef77934d0f0473dc9cd6c2e4e793d8/wiki/images/Dashboard.png

authors:
  - name: "michealmueller"
    url: "https://github.com/michealmueller"

links:
  - type: GitHub
    url: michealmueller/BuildFinch
  - type: Download
    url: https://github.com/michealmueller/BuildFinch/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BuildFinch
    Comment: Track Expo EAS builds and download mobile packages
    Exec: BuildFinch
    Icon: io.github.michealmueller.BuildFinch
    Terminal: false
    Categories: Development
    Keywords: Expo
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|michealmueller|BuildFinch|latest|BuildFinch-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT
---
