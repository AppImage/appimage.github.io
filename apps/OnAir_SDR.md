---
layout: app

permalink: /OnAir_SDR/
description: "Digital TV receiver for HackRF and other software-defined radios"
license: "GPL-3.0"

icons:
  - OnAir_SDR/icons/1024x1024/onair.png

screenshots:
  - OnAir_SDR/screenshot.png

authors:
  - name: "adswill"
    url: "https://github.com/adswill"

links:
  - type: GitHub
    url: adswill/OnAir-SDR
  - type: Download
    url: https://github.com/adswill/OnAir-SDR/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OnAir SDR
    GenericName: DVB-T2 / DVB-T / ATSC receiver
    Comment: Digital TV receiver for HackRF and other software-defined radios
    Exec: onair
    Icon: onair
    Terminal: false
    Categories: AudioVideo
    Keywords: DVB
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
