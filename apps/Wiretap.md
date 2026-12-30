---
layout: app

permalink: /Wiretap/
description: "Wiretap is a local-first application firewall and network observer: live map of outbound connections, per-process attribution, Sigma rules, offline GeoIP, one-click blocking. No account, no telemetry."
license: "AGPL-3.0"

icons:
  - Wiretap/icons/512x512/wiretap.png

screenshots:
  - Wiretap/screenshot.png

authors:
  - name: "aixisstudio"
    url: "https://github.com/aixisstudio"

links:
  - type: GitHub
    url: aixisstudio/Wiretap
  - type: Download
    url: https://github.com/aixisstudio/Wiretap/releases

desktop:
  Desktop Entry:
    Name: Wiretap
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: wiretap
    StartupWMClass: Wiretap
    X-AppImage-Version: 1.10.2
    Comment: 'Wiretap is a local-first application firewall and network observer: live
      map of outbound connections, per-process attribution, Sigma rules, offline GeoIP,
      one-click blocking. No account, no telemetry.'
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"wiretap","version":"1.10.2","description":"Wiretap — application firewall and real-time network monitor / pare-feu applicatif et moniteur réseau en temps réel","main":"main.js","license":"AGPL-3.0-or-later","homepage":"https://github.com/aixisstudio/Wiretap","desktopName":"Wiretap","author":"aiXis Studio","dependencies":{"electron-updater":"^6.8.11"},"overrides":{"minimatch":"^11.0.7","tar":"^8.0.0","semver":"^7.8.6"}}
---
