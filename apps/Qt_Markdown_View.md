---
layout: app

permalink: /Qt_Markdown_View/
description: "Read Markdown documents, and edit them when needed"
license: "GPL-3.0-only"

icons:
  - Qt_Markdown_View/icons/256x256/qtmdview.png

screenshots:
  - Qt_Markdown_View/screenshot.png

authors:
  - name: "coozoo"
    url: "https://github.com/coozoo"

links:
  - type: GitHub
    url: coozoo/qtmdview
  - type: Download
    url: https://github.com/coozoo/qtmdview/releases

desktop:
  Desktop Entry:
    Type: Application
    Categories: Utility
    Name: Qt Markdown View
    GenericName: Markdown Viewer
    Comment: Read Markdown documents, and edit them when needed
    Keywords: markdown
    Exec: qtmdview %F
    Icon: qtmdview
    MimeType: text/markdown
    Terminal: false
    X-AppImage-Version: 0.02-202701010151
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|coozoo|qtmdview|latest|Qt_Markdown_View-x86_64.AppImage.zsync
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
