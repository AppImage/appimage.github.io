---
layout: app

permalink: /MirrOS/
description: "Open-source iPhone screen mirroring, audio streaming, screen recording, and USB HID control for Windows, Linux, and Android (scrcpy for iOS)"
license: "MIT"

icons:
  - MirrOS/icons/256x256/mirros.png

screenshots:
  - MirrOS/screenshot.png

authors:
  - name: "Cristiant2608"
    url: "https://github.com/Cristiant2608"

links:
  - type: GitHub
    url: Cristiant2608/MirrOS
  - type: Download
    url: https://github.com/Cristiant2608/MirrOS/releases

desktop:
  Desktop Entry:
    Name: Mirros
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mirros
    StartupWMClass: Mirros
    X-AppImage-Version: 1.7.0
    Comment: Open-source iPhone screen mirroring, audio streaming, screen recording,
      and USB HID control for Windows, Linux, and Android (scrcpy for iOS)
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
    X-AppImage-Payload-License: MIT

electron: {"name":"mirros","version":"1.7.0","description":"Open-source iPhone screen mirroring, audio streaming, screen recording, and USB HID control for Windows, Linux, and Android (scrcpy for iOS)","main":"desktop/main.cjs","repository":{"type":"git","url":"git+https://github.com/Cristiant2608/mirros.git"},"author":"Cristian Torres","license":"MIT","type":"commonjs","bugs":{"url":"https://github.com/Cristiant2608/mirros/issues"},"homepage":"https://github.com/Cristiant2608/mirros#readme","dependencies":{"lucide-react":"^1.89.0","react":"^19.3.1","react-dom":"^19.3.1"},"engines":{"node":">=22.12.0"},"packageManager":"pnpm@10.5.2","overrides":{"@electron/get":{"global-agent":"4.1.3"},"cross-spawn":"^7.1.0","fast-uri":"^3.1.9","minimatch":"^11.0.12","@electron/asar":"^4.3.4","tar":"^8.0.2","plist":">=5.0.1"},"pnpm":{"overrides":{"@electron/get>global-agent":"4.1.3","cross-spawn":"^7.1.0","fast-uri":"^3.1.9","minimatch":"^11.0.12","@electron/asar":"^4.3.4","semver@>=7.0.0 <7.8.6":"7.8.6","app-builder-lib>electron-builder-squirrel-windows":"-","tar":"^8.0.2","plist":">=5.0.1"},"onlyBuiltDependencies":["electron-winstaller"]}}
---
