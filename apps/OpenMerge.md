---
layout: app

permalink: /OpenMerge/
description: "A Git client with the IntelliJ IDEA way of working"
license: "Apache-2.0"

icons:
  - OpenMerge/icons/128x128/openmerge.png

screenshots:
  - OpenMerge/screenshot.png

authors:
  - name: "chenyuntaot"
    url: "https://github.com/chenyuntaot"

links:
  - type: GitHub
    url: chenyuntaot/open-merge
  - type: Download
    url: https://github.com/chenyuntaot/open-merge/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: A Git client with the IntelliJ IDEA way of working
    Exec: openmerge
    StartupWMClass: openmerge
    Icon: openmerge
    Name: OpenMerge
    Terminal: false
    Type: Application
    Actions: new-window
  Desktop Action new-window:
    Name: New Window
    Name[zh]: 新建窗口
    Exec: openmerge --new-window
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
    X-AppImage-Payload-License: Apache-2.0
---
