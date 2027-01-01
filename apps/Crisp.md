---
layout: app

permalink: /Crisp/
description: "Capture and annotate screenshots or browse clipboard history"
license: "GPL-3.0-or-later"

icons:
  - Crisp/icons/scalable/crisp.svg
screenshots:
- https://github.com/KiritoXDone/crisp/raw/main/release/linux/history.png

authors:
  - name: "KiritoXDone"
    url: "https://github.com/KiritoXDone"

links:
  - type: GitHub
    url: KiritoXDone/crisp
  - type: Download
    url: https://github.com/KiritoXDone/crisp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Crisp
    GenericName: Screenshot and Clipboard Manager
    Comment: Capture and annotate screenshots or browse clipboard history
    Exec: crisp
    Icon: crisp
    Terminal: false
    StartupNotify: false
    Categories: Utility
    Actions: CaptureRegion
  Desktop Action CaptureRegion:
    Name: Capture Region
    Exec: crisp capture --live
  Desktop Action ClipboardHistory:
    Name: Clipboard History
    Exec: crisp history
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
    X-AppImage-Payload-License: GPL-3.0
---
