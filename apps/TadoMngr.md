---
layout: app

permalink: /TadoMngr/
description: "Independent Electron client for the classic tado° and tado° X protocol"
license: "GPL-3.0"

icons:
  - TadoMngr/icons/1024x1024/tadomngr.png

screenshots:
  - TadoMngr/screenshot.png

authors:
  - name: "hansipie"
    url: "https://github.com/hansipie"

links:
  - type: GitHub
    url: hansipie/TadoMngr
  - type: Download
    url: https://github.com/hansipie/TadoMngr/releases

desktop:
  Desktop Entry:
    Name: Tado-Manager
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: tadomngr
    StartupWMClass: Tado-Manager
    X-AppImage-Version: 1.5.0
    Comment: Independent Electron client for the classic tado° and tado° X protocol
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"tadomngr","version":"1.5.0","private":true,"description":"Independent Electron client for the classic tado° and tado° X protocol","license":"GPL-3.0-or-later","author":"hansipie","homepage":"https://github.com/hansipie/TadoMngr","repository":{"type":"git","url":"https://github.com/hansipie/TadoMngr.git"},"type":"module","main":"electron/entry.mjs","engines":{"node":">=22"},"dependencies":{"hap-controller":"0.10.2"},"overrides":{"tar":"8.1.7","node-gyp":{"tar":"7.5.24"}}}
---
