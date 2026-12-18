---
layout: app

permalink: /tz-ps-conductor/
license: "Apache-2.0"

icons:
  - tz-ps-conductor/icons/512x512/tz-ps-composer-desktop.png

screenshots:
  - tz-ps-conductor/screenshot.png

authors:
  - name: "transition-zero"
    url: "https://github.com/transition-zero"

links:
  - type: GitHub
    url: transition-zero/tz-ps-conductor
  - type: Download
    url: https://github.com/transition-zero/tz-ps-conductor/releases

desktop:
  Desktop Entry:
    Name: Conductor
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: tz-ps-composer-desktop
    StartupWMClass: Conductor
    X-AppImage-Version: 1.0.0-rc.2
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"tz-ps-composer-desktop","productName":"Conductor","version":"1.0.0-rc.2","private":true,"license":"Apache-2.0","type":"module","main":"dist/main.js","engines":{"node":">=22.18 <23 || >=23.6"},"devEngines":{"runtime":{"name":"node","version":">=22.18 <23 || >=23.6","onFail":"error"}},"dependencies":{"electron-updater":"6.8.11"},"userpilotToken":"STG-NX-ae1d0fdc"}
---
