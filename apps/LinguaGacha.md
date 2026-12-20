---
layout: app

permalink: /LinguaGacha/
description: "All-in-One Translation AGENT Harness"

icons:
  - LinguaGacha/icons/512x512/linguagacha.png

screenshots:
  - LinguaGacha/screenshot.png

authors:
  - name: "neavo"
    url: "https://github.com/neavo"

links:
  - type: GitHub
    url: neavo/LinguaGacha
  - type: Download
    url: https://github.com/neavo/LinguaGacha/releases

desktop:
  Desktop Entry:
    Name: LinguaGacha
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: linguagacha
    StartupWMClass: LinguaGacha
    X-AppImage-Version: 0.152.0
    Comment: All-in-One Translation AGENT Harness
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"LinguaGacha","version":"0.152.0","private":true,"description":"All-in-One Translation AGENT Harness","author":"neavo","type":"module","main":"build/dist-electron/index.js","backendParserPackages":["@ruby/prism","oxc-parser","web-tree-sitter"],"bundledTools":{"uv":"0.14.0"}}
---
