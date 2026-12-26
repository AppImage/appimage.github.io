---
layout: app

permalink: /Beat_Data_Generator/
description: "Music beat-marker editor built with Electron + Vue 3 + TypeScript + Tailwind CSS"
license: "GPL-3.0-only"

icons:
  - Beat_Data_Generator/icons/396x396/beat-data-generator.png
screenshots:
- https://raw.githubusercontent.com/BUGJI/beat_data_generator/dev/docs/screenshots/main.png

authors:
  - name: "BUGJI"
    url: "https://github.com/BUGJI"

links:
  - type: GitHub
    url: BUGJI/beat_data_generator
  - type: Download
    url: https://github.com/BUGJI/beat_data_generator/releases

desktop:
  Desktop Entry:
    Name: Beat Data Generator
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: beat-data-generator
    StartupWMClass: beat-data-generator
    X-AppImage-Version: 0.3.20
    Comment: Music beat-marker editor built with Electron + Vue 3 + TypeScript + Tailwind
      CSS
    Categories: AudioVideo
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"beat-data-generator","version":"0.3.20","description":"Music beat-marker editor built with Electron + Vue 3 + TypeScript + Tailwind CSS","main":"./out/main/index.js","author":"BUGJI","desktopName":"beat-data-generator.desktop","license":"GPL-3.0","dependencies":{"@fontsource-variable/inter":"^5.3.1","@fontsource-variable/jetbrains-mono":"^5.3.1","@fontsource-variable/noto-sans-sc":"^5.3.2","@lucide/vue":"^1.46.0","electron-log":"^5.4.4","electron-updater":"^6.6.2","fflate":"^0.8.3","pinia":"^3.0.4","pleco-xa":"^2.0.5","reka-ui":"^2.10.4","signalsmith-stretch":"^1.3.2","slimdown-js":"^1.5.4","soundtouchjs":"^0.3.0","vue":"^3.5.42","vue-i18n":"^11.5.2","zod":"^4.6.6"}}
---
