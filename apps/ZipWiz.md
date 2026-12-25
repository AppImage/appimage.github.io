---
layout: app

permalink: /ZipWiz/
description: "Create and extract archives"
license: "Apache-2.0"

icons:
  - ZipWiz/icons/256x256/com.batchrouter.ZipWiz.png

screenshots:
  - ZipWiz/screenshot.png

authors:
  - name: "BatchRouter"
    url: "https://github.com/BatchRouter"

links:
  - type: GitHub
    url: BatchRouter/ZipWiz
  - type: Download
    url: https://github.com/BatchRouter/ZipWiz/releases

desktop:
  Desktop Entry:
    X-AppImage-Name: ZipWiz
    X-AppImage-Version: 0.3.11
    X-AppImage-Arch: x86_64
    X-AppImage-Homepage: https://github.com/BatchRouter/ZipWiz
    X-AppImage-UpdateURL: https://github.com/BatchRouter/ZipWiz
    Type: Application
    Name: ZipWiz
    Comment: Create and extract archives
    Exec: zipwiz-desktop %F
    Icon: com.batchrouter.ZipWiz
    Terminal: false
    Categories: Utility
    MimeType: application/x-zipwiz
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|BatchRouter|ZipWiz|latest|zipwiz-linux-x64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0
---
