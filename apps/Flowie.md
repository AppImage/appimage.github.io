---
layout: app

permalink: /Flowie/
description: "A fast, keyboard-first outliner for thinking in lists"
license: "GPL-3.0"

icons:
  - Flowie/icons/128x128/flowie.spokey.cn.png

screenshots:
  - Flowie/screenshot.png

authors:
  - name: "wesleyel"
    url: "https://github.com/wesleyel"

links:
  - type: GitHub
    url: wesleyel/flowie
  - type: Download
    url: https://github.com/wesleyel/flowie/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Flowie
    GenericName: Outliner
    GenericName[zh_CN]: 大纲笔记
    Comment: A fast, keyboard-first outliner for thinking in lists
    Comment[zh_CN]: 键盘优先，用列表思考
    Exec: flowie %F
    Icon: flowie.spokey.cn
    Terminal: false
    Categories: Office
    Keywords: outline
    Keywords[zh_CN]: 大纲
    MimeType: application/x-flowie-package
    StartupNotify: true
    StartupWMClass: flowie.spokey.cn
    X-AppImage-Version: 1.1.1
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
    X-AppImage-Payload-License: GPL-3.0
---
