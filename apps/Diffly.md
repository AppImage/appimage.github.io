---
layout: app

permalink: /Diffly/
description: "Desktop diff tool for Windows, macOS, and Linux."
license: "GPL-3.0"

icons:
  - Diffly/icons/256x256/diffly.png

screenshots:
  - Diffly/screenshot.png

authors:
  - name: "svenbuild"
    url: "https://github.com/svenbuild"

links:
  - type: GitHub
    url: svenbuild/diffly
  - type: Download
    url: https://github.com/svenbuild/diffly/releases

desktop:
  Desktop Entry:
    Name: Diffly
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: diffly
    StartupWMClass: Diffly
    X-AppImage-Version: 0.2.5
    Comment: Desktop diff tool for Windows, macOS, and Linux.
    Categories: Development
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"diffly","private":true,"version":"0.2.5","description":"Desktop diff tool for Windows, macOS, and Linux.","license":"GPL-3.0-only","type":"module","main":"out/main/main.cjs","dependencies":{"@pierre/diffs":"1.3.5","@pierre/trees":"^1.0.0-beta.4","diff":"9.0.0","electron-updater":"^6.6.2","material-file-icons":"^2.4.0"}}
---
