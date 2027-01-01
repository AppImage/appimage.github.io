---
layout: app

permalink: /FormLedger/
description: "FormLedger desktop app"
license: "Apache-2.0"

icons:
  - FormLedger/icons/128x128/formledger-desktop.png

screenshots:
  - FormLedger/screenshot.png

authors:
  - name: "nodemode-dev"
    url: "https://github.com/nodemode-dev"

links:
  - type: GitHub
    url: nodemode-dev/formledger
  - type: Download
    url: https://github.com/nodemode-dev/formledger/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: FormLedger desktop app
    Exec: formledger-desktop
    StartupWMClass: formledger-desktop
    Icon: formledger-desktop
    Name: FormLedger
    Terminal: false
    Type: Application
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
