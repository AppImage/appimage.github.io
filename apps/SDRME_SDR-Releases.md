---
layout: app

permalink: /SDRME_SDR-Releases/
description: "SDRME_SDR receives, processes and decodes radio signals with SDRplay RSP, RTL-SDR and Airspy receivers."
license: "GPL-3.0"

icons:
  - SDRME_SDR-Releases/icons/256x256/sdrme-sdr.png

screenshots:
  - SDRME_SDR-Releases/screenshot.png

authors:
  - name: "luisnjusa"
    url: "https://github.com/luisnjusa"

links:
  - type: GitHub
    url: luisnjusa/SDRME_SDR-Releases
  - type: Download
    url: https://github.com/luisnjusa/SDRME_SDR-Releases/releases

desktop:
  Desktop Entry:
    Name: SDRME_SDR
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: sdrme-sdr
    StartupWMClass: sdrme-sdr
    X-AppImage-Version: 0.2.104-alpha
    Comment: SDRME_SDR receives, processes and decodes radio signals with SDRplay RSP,
      RTL-SDR and Airspy receivers.
    Categories: HamRadio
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"sdrme-sdr","productName":"SDRME_SDR","version":"0.2.104-alpha","description":"SDRME_SDR: SDR receiver, processor and decoder for SDRplay, RTL-SDR and network radios","author":"SDRME_SDR project","license":"SEE LICENSE IN THIRD_PARTY_NOTICES.md","homepage":"https://github.com/luisnjusa/SDRME_SDR-Releases","desktopName":"sdrme-sdr.desktop","type":"module","main":"main.mjs"}
---
