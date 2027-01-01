---
layout: app

permalink: /Wednesday/
description: "A free, self-hosted work management app: boards, Gantt, calendar, automations and client links."
license: "AGPL-3.0"

icons:
  - Wednesday/icons/1024x1024/wednesday.png

screenshots:
  - Wednesday/screenshot.png

authors:
  - name: "InaGavazova"
    url: "https://github.com/InaGavazova"

links:
  - type: GitHub
    url: InaGavazova/wednesday
  - type: Download
    url: https://github.com/InaGavazova/wednesday/releases

desktop:
  Desktop Entry:
    Name: Wednesday
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: wednesday
    StartupWMClass: Wednesday
    X-AppImage-Version: 1.0.1
    Comment: 'A free, self-hosted work management app: boards, Gantt, calendar, automations
      and client links.'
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
    X-AppImage-Payload-License: AGPL-3.0
---
