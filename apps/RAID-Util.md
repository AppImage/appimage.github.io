---
layout: app

permalink: /RAID-Util/
description: "Manage Linux software RAID arrays with mdadm"
license: "MIT"

icons:
  - RAID-Util/icons/1024x1024/raid-util.png
screenshots:
- https://raw.githubusercontent.com/mijocecr/mijocecr/main/assets/raid-util.png

authors:
  - name: "mijocecr"
    url: "https://github.com/mijocecr"

links:
  - type: GitHub
    url: mijocecr/raid-util
  - type: Download
    url: https://github.com/mijocecr/raid-util/releases

desktop:
  Desktop Entry:
    Name: RAID Util
    GenericName: RAID Manager
    Comment: Manage Linux software RAID arrays with mdadm
    Exec: raid-util
    Icon: raid-util
    StartupWMClass: RAID-Util
    Terminal: false
    Type: Application
    Categories: System
    Keywords: raid
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mijocecr|raid-util|latest|RAID_Util-*-x86_64.AppImage.zsync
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
