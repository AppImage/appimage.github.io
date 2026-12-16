---
layout: app

permalink: /Ressac/
description: "A browser with an AI agent in its own workshop"
license: "MPL-2.0"

icons:
  - Ressac/icons/256x256/ressac.png

screenshots:
  - Ressac/screenshot.png

authors:
  - name: "kodolaHQ"
    url: "https://github.com/kodolaHQ"

links:
  - type: GitHub
    url: kodolaHQ/Ressac
  - type: Download
    url: https://github.com/kodolaHQ/Ressac/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Ressac
    GenericName: Web Browser
    GenericName[fr]: Navigateur web
    Comment: A browser with an AI agent in its own workshop
    Comment[fr]: Un navigateur avec un agent IA dans son propre atelier
    Exec: ressac %u
    Icon: ressac
    Terminal: false
    Categories: Network
    MimeType: text/html
    StartupNotify: true
    StartupWMClass: ressac-ressac
    X-AppImage-Version: 0.1.43
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://updates.getressac.app/updates/4c589fe088c405d7195140be9bb91433/linux/Ressac-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MPL-2.0
---
