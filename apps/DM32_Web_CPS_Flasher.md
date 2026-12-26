---
layout: app

permalink: /DM32_Web_CPS_Flasher/
description: "Offline codeplug editor for the DM-32UV (Open25-DM32): edit channels, zones and contacts, CSV and qdmr YAML, and read or write the radio over its USB cable."
license: "MIT"

icons:
  - DM32_Web_CPS_Flasher/icons/512x512/dm32-codeplug-editor.png

screenshots:
  - DM32_Web_CPS_Flasher/screenshot.png

authors:
  - name: "donttellmeimcute"
    url: "https://github.com/donttellmeimcute"

links:
  - type: GitHub
    url: donttellmeimcute/dm32-web-cps-flasher
  - type: Download
    url: https://github.com/donttellmeimcute/dm32-web-cps-flasher/releases

desktop:
  Desktop Entry:
    Name: DM32 Codeplug Editor
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: dm32-codeplug-editor
    StartupWMClass: DM32 Codeplug Editor
    X-AppImage-Version: 0.2.0
    Comment: 'Offline codeplug editor for the DM-32UV (Open25-DM32): edit channels,
      zones and contacts, CSV and qdmr YAML, and read or write the radio over its USB
      cable.'
    Categories: Utility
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
    X-AppImage-Payload-License: MIT

electron: {"name":"dm32-codeplug-editor","productName":"DM32 Codeplug Editor","version":"0.2.0","description":"Offline codeplug editor for the DM-32UV (Open25-DM32): edit channels, zones and contacts, CSV and qdmr YAML, and read or write the radio over its USB cable.","homepage":"https://github.com/donttellmeimcute/dm32-web-cps-flasher","main":"main.js","author":"lyra XE1POC","license":"MIT","private":true}
---
