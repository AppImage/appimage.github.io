---
layout: app

permalink: /Formicand/
description: "Formicand local multi-agent harness and task runtime"
license: "MIT"

icons:
  - Formicand/icons/1024x1024/formicand.png

screenshots:
  - Formicand/screenshot.png

authors:
  - name: "suntianc"
    url: "https://github.com/suntianc"

links:
  - type: GitHub
    url: suntianc/formicand
  - type: Download
    url: https://github.com/suntianc/formicand/releases

desktop:
  Desktop Entry:
    Name: Formicand
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: formicand
    StartupWMClass: Formicand
    X-AppImage-Version: 0.1.0-beta.1
    Comment: Formicand local multi-agent harness and task runtime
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: MIT
---
