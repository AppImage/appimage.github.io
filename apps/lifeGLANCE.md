---
layout: app

permalink: /lifeGLANCE/
description: "Your life, at a glance. A zoomable timeline for life's milestones, past and future."
license: "MIT"

icons:
  - lifeGLANCE/icons/128x128/lifeglance.png

screenshots:
  - lifeGLANCE/screenshot.png

authors:
  - name: "krelltunez"
    url: "https://github.com/krelltunez"

links:
  - type: GitHub
    url: krelltunez/lifeGLANCE
  - type: Download
    url: https://github.com/krelltunez/lifeGLANCE/releases

desktop:
  Desktop Entry:
    Name: lifeGLANCE
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: lifeglance
    StartupWMClass: lifeglance
    X-AppImage-Version: 5.4.0
    Keywords: timeline
    Comment: Your life, at a glance. A zoomable timeline for life's milestones, past
      and future.
    Categories: Office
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

electron: {"name":"lifeglance","desktopName":"lifeglance.desktop","version":"5.4.0","description":"Your life, at a glance. A zoomable timeline for life's milestones, past and future.","homepage":"https://www.glance-apps.com/apps/lifeglance","author":"GLANCE Apps <support@glance-apps.com>","private":true,"license":"MIT","type":"module","main":"electron/main.js","engines":{"node":">=22.13.0"},"dependencies":{"@capacitor/android":"^8.5.3","@capacitor/core":"^8.5.3","@capacitor/filesystem":"8.1.2","@capacitor/ios":"^8.5.3","@capacitor/share":"8.0.1","@glance-apps/billing":"0.2.4","@glance-apps/intents":"1.7.0","@glance-apps/sync":"2.5.0","date-fns":"^3.6.0","electron-updater":"6.8.11","i18next":"^26.3.1","i18next-browser-languagedetector":"^8.2.1","react":"^18.3.1","react-dom":"^18.3.1","react-i18next":"^17.0.8"},"overrides":{"sharp":"^0.35.6","tar":"^7.5.24","replace":{"minimatch":"^5.1.6"},"xcode":{"uuid":"^11.1.1"},"rimraf":{"glob":"^14.0.6"},"workbox-build":{"glob":"^14.0.6","source-map":"^0.8.0","source-map-support":{"source-map":"^0.6.1"}},"@trapezedev/project":{"conventional-changelog":"^8.1.1"},"terser":"^5.51.4","serialize-javascript":">=7.1.3","brace-expansion@1":"^1.1.21","@xmldom/xmldom@0.9":"^0.9.12","minimatch@9":"^11.0.10","minimatch@10":"^11.0.10","global-agent":"^4.1.8","eslint-plugin-react":{"eslint":"$eslint"}}}
---
