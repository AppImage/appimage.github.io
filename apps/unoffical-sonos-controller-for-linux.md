---
layout: app

permalink: /unoffical-sonos-controller-for-linux/
description: "Unoffical sonos controller for linux."
license: "MIT"

icons:
  - unoffical-sonos-controller-for-linux/icons/128x128/sonos-controller-unofficial.png

screenshots:
  - unoffical-sonos-controller-for-linux/screenshot.png

authors:
  - name: "pascalopitz"
    url: "https://github.com/pascalopitz"

links:
  - type: GitHub
    url: pascalopitz/unoffical-sonos-controller-for-linux
  - type: Download
    url: https://github.com/pascalopitz/unoffical-sonos-controller-for-linux/releases

desktop:
  Desktop Entry:
    Name: sonos-controller-unofficial
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: sonos-controller-unofficial
    StartupWMClass: sonos-controller-unofficial
    X-AppImage-Version: 0.4.0-rc1
    Comment: Unoffical sonos controller for linux.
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
    X-AppImage-Payload-License: MIT

electron: {"name":"sonos-controller-unofficial","description":"Unoffical sonos controller for linux.","version":"0.4.0-rc1","author":"Pascal Opitz <contact@pascalopitz.com>","main":"main.js","dependencies":{"array-union":"^3.0.1","bluebird":"^3.5.4","classnames":"^2.3.1","deep-equal":"^2.0.5","dotenv":"^16.0.0","electron-window-state":"^5.0.3","ip":"^2.0.1","ip-regex":"^4.3.0","lodash":"^4.17.21","mask-json":"^1.0.3","moment":"^2.29.1","mpris-service":"^2.1.2","omit-keys":"^0.1.0","react":"^18.2.0","react-dom":"^18.2.0","react-redux":"^7.2.5","react-tiny-virtual-list":"^2.2.0","react-virtualized-auto-sizer":"^1.0.7","redux":"^4.1.1","redux-actions":"^2.6.5","redux-promise":"^0.6.0","reselect":"^5.1.1","shallow-compare":"^1.2.2","sonos":"^1.15.0-alpha.5","sweetalert2":"^11.6.15","sweetalert2-react-content":"^5.0.6","url-regex-safe":"^4.0.0","use-is-in-viewport":"^1.0.9","uuid":"^10.0.0","wake-event":"^0.0.1"}}
---
