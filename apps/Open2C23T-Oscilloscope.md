---
layout: app

permalink: /Open2C23T-Oscilloscope/
description: "Open2C23T-Oscilloscope — Desktop Studio, Android Companion & Custom Firmware for the FNIRSI 2C23T Handheld Oscilloscope, Multimeter & DDS Function Generator"
license: "MIT"

icons:
  - Open2C23T-Oscilloscope/icons/512x512/open2c23t-oscilloscope.png

screenshots:
  - Open2C23T-Oscilloscope/screenshot.png

authors:
  - name: "Daddelgreis74"
    url: "https://github.com/Daddelgreis74"

links:
  - type: GitHub
    url: Daddelgreis74/Open2C23T-Oscilloscope
  - type: Download
    url: https://github.com/Daddelgreis74/Open2C23T-Oscilloscope/releases

desktop:
  Desktop Entry:
    Name: Open2C23T-Oscilloscope
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: open2c23t-oscilloscope
    StartupWMClass: Open2C23T-Oscilloscope
    X-AppImage-Version: 1.7.0
    Comment: Open2C23T-Oscilloscope — Desktop Studio, Android Companion & Custom Firmware
      for the FNIRSI 2C23T Handheld Oscilloscope, Multimeter & DDS Function Generator
    Categories: Science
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

electron: {"name":"open2c23t-oscilloscope","productName":"Open2C23T-Oscilloscope","version":"1.7.0","description":"Open2C23T-Oscilloscope — Desktop Studio, Android Companion & Custom Firmware for the FNIRSI 2C23T Handheld Oscilloscope, Multimeter & DDS Function Generator","desktopName":"Open2C23T-Oscilloscope","main":"src/main.js","author":"Daddelgreis74","license":"MIT","dependencies":{"serialport":"^13.0.0"}}
---
