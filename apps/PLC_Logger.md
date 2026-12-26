---
layout: app

permalink: /PLC_Logger/
description: "SPS-Daten aufzeichnen und anzeigen"
license: "LGPL-3.0"

icons:
  - PLC_Logger/icons/256x256/PLCDatenlogger.png

screenshots:
  - PLC_Logger/screenshot.png

authors:
  - name: "franzhefekranz"
    url: "https://github.com/franzhefekranz"

links:
  - type: GitHub
    url: franzhefekranz/PLC_Logger
  - type: Download
    url: https://github.com/franzhefekranz/PLC_Logger/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: PLC Datenlogger
    Name[en]: PLC Datenlogger
    Comment: SPS-Daten aufzeichnen und anzeigen
    Comment[en]: Record and display PLC data
    Exec: AppRun %f
    Icon: PLCDatenlogger
    Categories: Utility
    Terminal: false
    Actions: Konfiguration
  Desktop Action Konfiguration:
    Name: Konfiguration
    Name[en]: Configuration
    Exec: AppRun --konfig
    Icon: PLCDatenlogger-konfiguration
  Desktop Action Ereignisse:
    Name: Ereignisprotokoll
    Name[en]: Event log
    Exec: AppRun --ereignisse
    Icon: PLCDatenlogger-ereignisse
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
    X-AppImage-Payload-License: LGPL-3.0
---
