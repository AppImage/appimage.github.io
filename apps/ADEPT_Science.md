---
layout: app

permalink: /ADEPT_Science/
description: "ADEPT Science — local-first, multi-harness Agent Development Environment for the Physical and Technical Sciences"
license: "MIT"

icons:
  - ADEPT_Science/icons/128x128/adept-science.png

screenshots:
  - ADEPT_Science/screenshot.png

authors:
  - name: "artur-shaikhutdinov"
    url: "https://github.com/artur-shaikhutdinov"

links:
  - type: GitHub
    url: artur-shaikhutdinov/ADEPT-Science
  - type: Download
    url: https://github.com/artur-shaikhutdinov/ADEPT-Science/releases

desktop:
  Desktop Entry:
    Name: ADEPT Science
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: adept-science
    StartupWMClass: ADEPT Science
    X-AppImage-Version: 0.0.1
    Comment: ADEPT Science — local-first, multi-harness Agent Development Environment
      for the Physical and Technical Sciences
    Categories: Science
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
    X-AppImage-Glibc-Required: GLIBC_2.42
    X-AppImage-Payload-License: MIT
---
