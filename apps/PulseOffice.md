---
layout: app

permalink: /PulseOffice/
description: "Documents, spreadsheets and presentations"
license: "GPL-3.0-only"

icons:
  - PulseOffice/icons/1024x1024/io.pulseoffice.PulseOffice.png
screenshots:
- https://pulseoffice.github.io/assets/ledger.png

authors:
  - name: "pulseoffice"
    url: "https://github.com/pulseoffice"

links:
  - type: GitHub
    url: pulseoffice/pulseoffice
  - type: Download
    url: https://github.com/pulseoffice/pulseoffice/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: PulseOffice
    GenericName: Office Suite
    Comment: Documents, spreadsheets and presentations
    Exec: PulseOffice %F
    Icon: io.pulseoffice.PulseOffice
    Terminal: false
    Categories: Office
    MimeType: application/vnd.oasis.opendocument.text
    StartupWMClass: PulseOffice
    X-AppImage-Version: 0.14.2
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|pulseoffice|pulseoffice|latest|PulseOffice-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0
---
