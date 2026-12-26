---
layout: app

permalink: /oh-dsh/
description: "Oh-DSH: installable Desktop, Web, and TUI surfaces over DeepSeek Harness"
license: "MIT"

icons:
  - oh-dsh/icons/128x128/oh-dsh-desktop.png

screenshots:
  - oh-dsh/screenshot.png

authors:
  - name: "hust-open-atom-club"
    url: "https://github.com/hust-open-atom-club"

links:
  - type: GitHub
    url: hust-open-atom-club/oh-dsh
  - type: Download
    url: https://github.com/hust-open-atom-club/oh-dsh/releases

desktop:
  Desktop Entry:
    Name: Oh-DSH Desktop
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: oh-dsh-desktop
    StartupWMClass: oh-dsh-desktop
    X-AppImage-Version: 0.2.0
    Comment: 'Oh-DSH: installable Desktop, Web, and TUI surfaces over DeepSeek Harness'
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

electron: {"name":"@oh-dsh/desktop","productName":"Oh-DSH Desktop","version":"0.2.0","description":"Oh-DSH: installable Desktop, Web, and TUI surfaces over DeepSeek Harness","author":"dsh-external","desktopName":"oh-dsh-desktop.desktop","private":true,"ohDshRuntimeContract":1,"type":"module","main":"dist/main.js","bin":{"ohdsh":"bin/ohdsh"},"exports":{".":{"default":"./dist/plugin.js"},"./client":"./dist/client.js","./cordis.patch.yml":"./dist/cordis.patch.yml","./package.json":"./package.json"},"files":["dist/plugin.js","dist/client.js","dist/client.js.map","dist/cordis.patch.yml","dist/ohdsh.js","bin/ohdsh","bin/ohdsh.cmd"],"dsh":{"bundle":{"patch":"./dist/cordis.patch.yml"},"client":{"inject":["@oh-dsh/desktop-frame","@oh-dsh/panel-controls","@oh-dsh/pinned-summary","@oh-dsh/sidebar","@oh-dsh/plugin-marketplace"],"platform":"web","immediately":true}},"dependencies":{"electron-updater":"6.8.9","semver":"7.7.4"},"optionalDependencies":{"@deepseek-ai/node-addon-landlock-run-linux-x64":"0.1.1"},"engines":{"node":">=24"}}
---
