---
layout: app

permalink: /DeepWrite/
description: "DeepWrite local desktop writing client"

icons:
  - DeepWrite/icons/1024x1024/deepwrite.png

screenshots:
  - DeepWrite/screenshot.png

authors:
  - name: "swjybky"
    url: "https://github.com/swjybky"

links:
  - type: GitHub
    url: swjybky/deepwrite
  - type: Download
    url: https://github.com/swjybky/deepwrite/releases

desktop:
  Desktop Entry:
    Name: DeepWrite
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: deepwrite
    StartupWMClass: DeepWrite
    X-AppImage-Version: 1.9.8
    Comment: DeepWrite local desktop writing client
    Categories: Office
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"@deepwrite/desktop","version":"1.9.8","description":"DeepWrite local desktop writing client","private":true,"type":"module","main":"out/main/index.js","homepage":"https://github.com/swjybky/deepwrite","desktopName":"DeepWrite"}
---
