---
layout: app

permalink: /partnerit/
description: "Terminals, remote desktops and a knowledge base for IT administrators and DevOps engineers"
license: "AGPL-3.0"

icons:
  - partnerit/icons/128x128/partnerit-app.png

screenshots:
  - partnerit/screenshot.png

authors:
  - name: "PartnerIT-pl"
    url: "https://github.com/PartnerIT-pl"

links:
  - type: GitHub
    url: PartnerIT-pl/partnerit
  - type: Download
    url: https://github.com/PartnerIT-pl/partnerit/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: PartnerIT
    Comment: Terminals, remote desktops and a knowledge base for IT administrators and
      DevOps engineers
    Exec: partnerit-app
    Icon: partnerit-app
    Terminal: false
    Categories: Development
    StartupWMClass: partnerit-app
    X-AppImage-Version: v0.2.9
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
    X-AppImage-Payload-License: AGPL-3.0
---
