---
layout: app

permalink: /GitXium/
description: "See what changed, change it safely, stay in sync"
license: "Apache-2.0"

icons:
  - GitXium/icons/128x128/cn.vanjay.GitXium.png

screenshots:
  - GitXium/screenshot.png

authors:
  - name: "wangwanjie"
    url: "https://github.com/wangwanjie"

links:
  - type: GitHub
    url: wangwanjie/GitXium
  - type: Download
    url: https://github.com/wangwanjie/GitXium/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: GitXium
    GenericName: Git Client
    GenericName[zh_CN]: Git 客户端
    Comment: See what changed, change it safely, stay in sync
    Comment[zh_CN]: 看懂改动、放心修改、轻松同步
    Exec: gitxium-app %U
    Icon: cn.vanjay.GitXium
    Terminal: false
    Categories: Development
    MimeType: x-scheme-handler/gitxium
    StartupWMClass: cn.vanjay.GitXium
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
