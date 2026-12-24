---
layout: app

permalink: /opendictate-desktop/
description: "Dictate into any app, and get the record of your meetings"
license: "MIT"

icons:
  - opendictate-desktop/icons/128x128/opendictate.png

screenshots:
  - opendictate-desktop/screenshot.png

authors:
  - name: "burakgon"
    url: "https://github.com/burakgon"

links:
  - type: GitHub
    url: burakgon/opendictate-desktop
  - type: Download
    url: https://github.com/burakgon/opendictate-desktop/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Dictate into any app, and get the record of your meetings
    Exec: opendictate
    StartupWMClass: opendictate
    Icon: opendictate
    Name: OpenDictate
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
    X-AppImage-Payload-License: MIT
---
