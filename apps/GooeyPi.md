---
layout: app

permalink: /GooeyPi/
description: "A desktop workspace for Pi, OMP, and Prime Agent"
license: "MIT"

icons:
  - GooeyPi/icons/1024x1024/gooeypi.png

screenshots:
  - GooeyPi/screenshot.png

authors:
  - name: "am-will"
    url: "https://github.com/am-will"

links:
  - type: GitHub
    url: am-will/gooey-pi
  - type: Download
    url: https://github.com/am-will/gooey-pi/releases

desktop:
  Desktop Entry:
    Name: GooeyPi
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: gooeypi
    StartupWMClass: gooeypi
    X-AppImage-Version: 1.1.21
    Comment: A desktop workspace for Pi, OMP, and Prime Agent
    Categories: Development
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
    X-AppImage-Glibc-Required: GLIBC_2.38
    X-AppImage-Payload-License: MIT

electron: {"name":"gooeypi","version":"1.1.21","private":true,"description":"A desktop workspace for Pi, OMP, and Prime Agent","main":"out/main/index.js","desktopName":"gooeypi.desktop","author":{"name":"GooeyPi contributors","email":"42459108+am-will@users.noreply.github.com"},"homepage":"https://github.com/am-will/gooey-pi","license":"MIT","type":"module","dependencies":{"electron-updater":"^6.8.9","js-yaml":"^5.3.0","node-pty":"^1.1.0","prime-agent":"file:vendor/prime-agent-0.7.0-gooeypi.1.tgz","prime-agent-ai":"file:vendor/prime-agent-ai-0.7.0-gooeypi.1.tgz","rrule":"^2.8.1","zeromq":"^6.1.2"},"overrides":{"@earendil-works/pi-agent-core":"file:vendor/prime-agent-core-0.7.0.tgz","@earendil-works/pi-ai":"$prime-agent-ai","@earendil-works/pi-tui":"file:vendor/prime-agent-tui-0.7.0.tgz","basic-ftp":"^6.2.3","extract-zip":"npm:@electron-internal/extract-zip@1.0.5"},"engines":{"node":">=24.15.0","npm":">=12.0.2"},"packageManager":"npm@12.0.2"}
---
