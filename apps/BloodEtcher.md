---
layout: app

permalink: /BloodEtcher/
description: "Write OS images to USB sticks and SD cards"
license: "MIT"

icons:
  - BloodEtcher/icons/scalable/bloodetcher.svg
screenshots:
- https://raw.githubusercontent.com/Mouhand-Kaddo/bloodetcher/v0.1.1/docs/writing.png

authors:
  - name: "Mouhand-Kaddo"
    url: "https://github.com/Mouhand-Kaddo"

links:
  - type: GitHub
    url: Mouhand-Kaddo/bloodetcher
  - type: Download
    url: https://github.com/Mouhand-Kaddo/bloodetcher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BloodEtcher
    Comment: Write OS images to USB sticks and SD cards
    Exec: bloodetcher %f
    Icon: bloodetcher
    Terminal: false
    Categories: System
    Keywords: usb
    MimeType: application/vnd.efi.iso
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Mouhand-Kaddo|bloodetcher|latest-all|BloodEtcher-*-x86_64.AppImage.zsync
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
