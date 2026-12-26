---
layout: app

permalink: /The_Ivory_Tower/
description: "Zero-fork Electron desktop app for The Ivory Tower Studio (bundles @deepseek-ai/dsh@0.2.2-rc.5 + all 10 Studio modules)."
license: "AGPL-3.0"

icons:
  - The_Ivory_Tower/icons/512x512/ivory-desktop.png

screenshots:
  - The_Ivory_Tower/screenshot.png

authors:
  - name: "janpauldahlke"
    url: "https://github.com/janpauldahlke"

links:
  - type: GitHub
    url: janpauldahlke/the-ivory-tower
  - type: Download
    url: https://github.com/janpauldahlke/the-ivory-tower/releases

desktop:
  Desktop Entry:
    Name: Ivory Tower
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: ivory-desktop
    StartupWMClass: io.github.janpauldahlke.ivorytower
    X-AppImage-Version: 0.2.9
    Comment: Zero-fork Electron desktop app for The Ivory Tower Studio (bundles @deepseek-ai/dsh@0.2.2-rc.5
      + all 10 Studio modules).
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.32
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"ivory-desktop","version":"0.2.9","description":"Zero-fork Electron desktop app for The Ivory Tower Studio (bundles @deepseek-ai/dsh@0.2.2-rc.5 + all 10 Studio modules).","homepage":"https://the-ivory-tower.app","private":true,"license":"AGPL-3.0-or-later","author":{"name":"Jan (HagbardCeline)","email":"janpauldahlke@gmail.com"},"type":"module","main":"src/main.mjs","desktopName":"io.github.janpauldahlke.ivorytower.desktop"}
---
