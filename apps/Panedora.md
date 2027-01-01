---
layout: app

permalink: /Panedora/
description: "Panedora"

icons:
  - Panedora/icons/256x256/panedora.png

screenshots:
  - Panedora/screenshot.png

authors:
  - name: "MitchellBrovarnik"
    url: "https://github.com/MitchellBrovarnik"

links:
  - type: GitHub
    url: MitchellBrovarnik/Panedora
  - type: Download
    url: https://github.com/MitchellBrovarnik/Panedora/releases

desktop:
  Desktop Entry:
    Name: Panedora
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: panedora
    StartupWMClass: panedora
    X-AppImage-Version: 2.0.4
    Comment: Panedora
    Categories: Audio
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

electron: {"name":"panedora","desktopName":"panedora.desktop","version":"2.0.4","description":"Panedora","repository":"github:MitchellBrovarnik/Panedora","main":"main.js","engines":{"node":">=22.12.0"},"author":"Mitchell Brovarnik <mitchellbrovarnik@example.com>","license":"CC-BY-NC-ND-4.0","overrides":{"tar@7":"8.1.9","semver@7.7.x":"7.8.6","minimatch@>=7 <11.0.8":"11.0.13","@electron/asar@3":"4.3.4","@electron/universal@2":"3.0.6"}}
---
