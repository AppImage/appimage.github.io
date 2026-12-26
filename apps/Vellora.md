---
layout: app

permalink: /Vellora/
description: "Read and edit Markdown documents"
license: "MIT"

icons:
  - Vellora/icons/256x256/vellora.png

screenshots:
  - Vellora/screenshot.png

authors:
  - name: "mirad-tech"
    url: "https://github.com/mirad-tech"

links:
  - type: GitHub
    url: mirad-tech/vellora
  - type: Download
    url: https://github.com/mirad-tech/vellora/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Vellora
    GenericName: Markdown Editor
    GenericName[zh_CN]: Markdown 编辑器
    Comment: Read and edit Markdown documents
    Comment[zh_CN]: 阅读和编辑 Markdown 文档
    Exec: vellora %F
    Icon: vellora
    Terminal: false
    Categories: Utility
    MimeType: text/markdown
    Keywords: markdown
    Keywords[zh_CN]: markdown
    StartupNotify: true
    StartupWMClass: vellora
    X-AppImage-Version: 0.1.8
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT
---
